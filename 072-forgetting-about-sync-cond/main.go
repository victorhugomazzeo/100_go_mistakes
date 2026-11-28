// Mistake #72: Forgetting about sync.Cond
//
// A value sent on a channel reaches only one receiver, and close can notify
// everyone only once. To notify several goroutines, again and again, that a
// shared state changed, use sync.Cond and Broadcast.
package main

import (
	"fmt"
	"sync"
)

func main() {
	mistake()
	fix()
}

// Donation is a balance that several goroutines watch. cond.L is the mutex
// that protects balance; cond wakes up the goroutines waiting for a change.
type Donation struct {
	cond    *sync.Cond
	balance int
}

// mistake notifies balance changes through a channel, but each value sent on a
// channel reaches only one receiver.
func mistake() {
	ch := make(chan int)
	var wg sync.WaitGroup
	g := []int{10, 15}

	// One listener goroutine per goal, both reading from the same channel.
	for _, goal := range g {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for balance := range ch {
				if balance >= goal {
					fmt.Printf("mistake: goal $%d reached at $%d\n", goal, balance)
					return
				}
			}

			// The channel was closed and this listener never got a balance
			// that reached its goal.
			fmt.Printf("mistake: goal $%d never notified\n", goal)
		}()
	}

	// One donation reaches both goals, but this value goes to only one of the
	// two listeners. The other one keeps waiting.
	ch <- 20

	// close ends the range loop of the listener still waiting: it leaves
	// without ever seeing the balance of 20.
	close(ch)
	wg.Wait()
}

// fix keeps the balance in shared state and uses sync.Cond to wake up every
// listener each time the balance changes.
func fix() {
	// The Cond needs a lock (cond.L) that protects balance.
	d := &Donation{cond: sync.NewCond(&sync.Mutex{})}
	var wg sync.WaitGroup
	g := []int{10, 15}

	for _, goal := range g {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// Hold the lock while reading balance.
			d.cond.L.Lock()

			// Check the balance first: if the goal is already reached, there
			// is nothing to wait for. Otherwise Wait releases the lock, sleeps
			// until a Broadcast, takes the lock back and the loop checks the
			// balance again, since a wake-up only means "something changed".
			for d.balance < goal {
				d.cond.Wait()
			}

			fmt.Printf("fix: goal $%d reached at $%d\n", goal, d.balance)
			d.cond.L.Unlock()
		}()
	}

	// The donation: change balance while holding the lock.
	d.cond.L.Lock()
	d.balance = 20
	d.cond.L.Unlock()

	// Wake up every listener waiting, not just one. This can be called again
	// on every new donation, unlike close on a channel.
	d.cond.Broadcast()

	wg.Wait()
}
