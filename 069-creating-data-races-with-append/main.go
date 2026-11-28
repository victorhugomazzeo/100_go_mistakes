// Mistake #69: Creating data races with append
//
// When a slice has spare capacity, append writes into its backing array, so
// goroutines appending to the same shared slice race on the same element.
// Give each goroutine its own copy before appending.
package main

import (
	"fmt"
	"sync"
)

func main() {
	mistake()
	fix()
}

func mistake() {
	// Shared slice: len 0, cap 1. Its backing array has one free slot.
	s := make([]int, 0, 1)
	var s1, s2 []int

	// Waits for both goroutines before printing the results.
	var wg sync.WaitGroup
	wg.Add(2)

	// s has spare capacity, so append does not allocate: it writes 1 into
	// slot 0 of s's backing array, and s1 points to that same array.
	go func() {
		defer wg.Done()
		s1 = append(s, 1)
	}()

	// s still has len 0, so this append writes 2 into the same slot 0, at the
	// same time as the goroutine above: a data race. s2 points to the same
	// array too.
	go func() {
		defer wg.Done()
		s2 = append(s, 2)
	}()

	// s1 and s2 share one array, so they always show the same value: whichever
	// goroutine wrote last. One of the appends is lost.
	wg.Wait()
	fmt.Printf("mistake: s1:%v s2:%v\n", s1, s2)
}

func fix() {
	// Shared slice: len 0, cap 1. Its backing array has one free slot.
	s := make([]int, 0, 1)
	var s1, s2 []int

	// Waits for both goroutines before printing the results.
	var wg sync.WaitGroup
	wg.Add(2)

	// c is a copy of s with its own backing array (make allocates a new one,
	// copy fills it with s's elements). append writes 1 into c's array and
	// never touches s's array.
	go func() {
		defer wg.Done()
		c := make([]int, len(s), cap(s))
		copy(c, s)
		s1 = append(c, 1)
	}()

	// Same here, with a different copy: this goroutine writes 2 into its own
	// array, so the two goroutines never write to the same memory. No race.
	go func() {
		defer wg.Done()
		c := make([]int, len(s), cap(s))
		copy(c, s)
		s2 = append(c, 2)
	}()

	// s1 and s2 point to different arrays, so each keeps its own value.
	wg.Wait()
	fmt.Printf("fix: s1:%v s2:%v\n", s1, s2)
}
