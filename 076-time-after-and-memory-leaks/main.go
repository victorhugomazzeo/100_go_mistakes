// Mistake #76: time.After and memory leaks
//
// Before Go 1.23, every time.After in a loop created a timer that stayed in
// memory until it fired, so a one-hour time.After in a busy loop leaked. Reuse
// one timer with Reset. Since Go 1.23, unused timers are garbage collected.
package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	mistake()
	fix()
}

// runBeforeGo123 runs consume with the timer rules from before Go 1.23 and
// returns how many MB the heap grew. It sends 200,000 messages to consume and
// closes the channel at the end.
//
// GODEBUG=asynctimerchan=1 brings back the old timers, so the leak described
// in the book shows up again. It is set only while consume runs.
func runBeforeGo123(consume func(<-chan int)) uint64 {
	old := os.Getenv("GODEBUG")
	os.Setenv("GODEBUG", "asynctimerchan=1")
	defer os.Setenv("GODEBUG", old)

	ch := make(chan int)
	go func() {
		for i := range 200_000 {
			ch <- i
		}
		close(ch)
	}()

	before := heapMB()
	consume(ch)
	return heapMB() - before
}

// heapMB returns how many MB the heap holds after a garbage collection.
func heapMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc / 1024 / 1024
}

// consumeMistake reads messages and logs a warning after one hour without any.
func consumeMistake(ch <-chan int) {
	for {
		select {
		case _, ok := <-ch:
			// The channel was closed: no more messages.
			if !ok {
				return
			}

		// Each iteration calls time.After again, creating a new one-hour
		// timer. A message arrives first, so this timer is never used, but
		// before Go 1.23 it stayed in memory until it fired an hour later.
		// With 200,000 messages, 200,000 timers pile up.
		case <-time.After(time.Hour):
			fmt.Println("warning: no messages received")
		}
	}
}

func mistake() {
	// Runs with the old timer rules and measures the heap growth.
	heapGrowth := runBeforeGo123(consumeMistake)
	fmt.Printf("mistake: heap grew by %d MB\n", heapGrowth)
}

// consumeFix does the same as consumeMistake, but with a single timer.
func consumeFix(ch <-chan int) {
	// One timer, created once, outside the loop. Stop releases it when the
	// function returns.
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()

	for {
		// Restart the same timer for one more hour, instead of creating a new
		// one: the runtime never holds more than this single timer.
		timer.Reset(time.Hour)

		select {
		case _, ok := <-ch:
			// The channel was closed: no more messages.
			if !ok {
				return
			}
		// Fires only after one hour without messages.
		case <-timer.C:
			fmt.Println("warning: no messages received")
		}
	}
}

func fix() {
	// Same old timer rules as the mistake, but the heap does not grow.
	heapGrowth := runBeforeGo123(consumeFix)
	fmt.Printf("fix: heap grew by %d MB\n", heapGrowth)
}
