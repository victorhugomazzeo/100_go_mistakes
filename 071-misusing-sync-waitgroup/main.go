// Mistake #71: Misusing sync.WaitGroup
//
// Call wg.Add before starting the goroutine, not inside it. Otherwise Wait may
// run while the counter is still 0 and return before the goroutines finish.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	mistake()
	fix()
}

// countMistake starts 3 goroutines that each add 1 to v and should return 3.
func countMistake() int64 {
	// wg counts the goroutines still running; v is safe to add to from
	// several goroutines, so the only bug here is the WaitGroup.
	var wg sync.WaitGroup
	var v atomic.Int64

	for range 3 {
		// go only schedules the goroutine: it may start running after the
		// loop and even after wg.Wait below.
		go func() {
			// Too late: by the time this runs, Wait may have already seen a
			// counter of 0 and returned.
			wg.Add(1)
			v.Add(1)
			wg.Done()
		}()
	}

	// If no goroutine has called Add yet, the counter is 0 and Wait returns
	// right away, without waiting for anyone.
	wg.Wait()

	// Reads v before some (or all) goroutines added to it: 0, 1, 2 or 3.
	return v.Load()
}

// mistake runs countMistake 10 times to show the result changes every run.
func mistake() {
	var s []int64
	for range 10 {
		c := countMistake()
		s = append(s, c)
	}

	fmt.Println("mistake: ", s)
}

// countFix does the same work as countMistake, but always returns 3.
func countFix() int64 {
	var wg sync.WaitGroup
	var v atomic.Int64

	for range 3 {
		// Add runs here, in the goroutine that will call Wait, before go
		// starts the new goroutine. When the loop ends, the counter is
		// already 3, whether the goroutines have started or not.
		wg.Add(1)

		go func() {
			// Done runs when the goroutine finishes, even if it panics.
			defer wg.Done()
			v.Add(1)
		}()
	}

	// The counter is 3, so Wait returns only after the 3 calls to Done.
	wg.Wait()

	// Every goroutine has added to v by now: always 3.
	return v.Load()
}

func fix() {
	var s []int64
	for range 10 {
		c := countFix()
		s = append(s, c)
	}

	fmt.Println("fix: ", s)
}
