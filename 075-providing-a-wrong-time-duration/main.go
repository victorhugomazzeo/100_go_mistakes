// Mistake #75: Providing a wrong time duration
//
// A time.Duration counts nanoseconds, not milliseconds, so 1000 means 1µs.
// Always build durations with the time constants, such as time.Second.
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	mistake()
	fix()
}

// callWithTimeout runs a call that takes 100ms and gives it timeout to
// finish. It returns the context error if the timeout expires first.
func callWithTimeout(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	select {
	case <-time.After(100 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func mistake() {
	// A Duration counts nanoseconds: 1000 is 1000ns, which is 1µs. The
	// untyped constant 1000 compiles as a Duration without any warning.
	var timeout time.Duration = 1000

	// The 1µs timeout expires long before the 100ms call finishes.
	err := callWithTimeout(timeout)

	// %v prints the Duration with its unit, which reveals the bug: 1µs.
	fmt.Printf("mistake: timeout %v, err %v\n", timeout, err)
}

func fix() {
	// time.Millisecond is 1,000,000ns, so 1000 * time.Millisecond is 1s. The
	// unit is written in the code, so nobody has to guess it.
	timeout := 1000 * time.Millisecond

	// The 1s timeout leaves plenty of time for the 100ms call: no error.
	err := callWithTimeout(timeout)

	// %v prints 1s, the duration we meant.
	fmt.Printf("fix: timeout %v, err %v\n", timeout, err)
}
