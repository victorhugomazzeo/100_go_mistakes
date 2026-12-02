// Mistake #74: Copying a sync type
//
// A sync.Mutex must not be copied. A value receiver copies the whole struct,
// mutex included, so each call locks its own copy and protects nothing. Use a
// pointer receiver so every call shares the same mutex.
package main

import (
	"fmt"
	"sync"
)

func main() {
	mistake()
	fix()
}

// Counter counts hits by name. mu protects counters.
type Counter struct {
	mu       sync.Mutex
	counters map[string]int
}

// NewCounter returns a Counter with an empty map.
func NewCounter() Counter {
	return Counter{counters: map[string]int{}}
}

func (c Counter) incrementMistake(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counters[name]++
}

func mistake() {
	counter := NewCounter()
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		counter.incrementMistake("foo")
	}()

	go func() {
		defer wg.Done()
		counter.incrementMistake("bar")
	}()

	wg.Wait()
	fmt.Println("mistake: counters", counter.counters)
}

func (c *Counter) incrementFix(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counters[name]++
}

func fix() {
	counter := NewCounter()
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		counter.incrementFix("foo")
	}()

	go func() {
		defer wg.Done()
		counter.incrementFix("bar")
	}()

	wg.Wait()
	fmt.Println("fix: counters", counter.counters)
}
