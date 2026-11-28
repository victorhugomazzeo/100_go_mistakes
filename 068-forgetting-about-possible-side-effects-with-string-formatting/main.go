// Mistake #68: Forgetting about possible side effects with string formatting
//
// Formatting a value with %v or %s calls its String method. If String locks a
// mutex the caller already holds, formatting the value deadlocks.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

func main() {
	mistake()
	fix()
}

// Customer is safe for concurrent use: its fields are protected by mutex.
type Customer struct {
	mutex sync.RWMutex
	id    string
	age   int
}

// String implements fmt.Stringer, so %v and %s call it to format a Customer.
// It takes the read lock to read the fields safely.
func (c *Customer) String() string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return fmt.Sprintf("id %s, age %d", c.id, c.age)
}

// runWithTimeout runs f in a goroutine and returns its error. If f does not
// finish within 100ms, it gives up and reports a deadlock, so the program
// keeps running instead of crashing with "all goroutines are asleep".
func runWithTimeout(f func() error) error {
	done := make(chan error, 1)
	go func() { done <- f() }()

	select {
	case err := <-done:
		return err
	case <-time.After(100 * time.Millisecond):
		return errors.New("timed out: deadlock")
	}
}

func (c *Customer) UpdateAgeMistake(age int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if age < 0 {
		return fmt.Errorf("age should be positive for customer %v", c)
	}

	c.age = age

	return nil
}

func (c *Customer) UpdateAgeFix(age int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if age < 0 {
		return fmt.Errorf("age should be positive for customer %v", c.id)
	}

	c.age = age

	return nil
}

func mistake() {
	c := &Customer{id: "c1"}
	err := runWithTimeout(func() error {
		return c.UpdateAgeMistake(-1)
	})

	fmt.Println("mistake:", err)
}

func fix() {
	c := &Customer{id: "c1"}
	err := runWithTimeout(func() error {
		return c.UpdateAgeFix(-1)
	})

	fmt.Println("fix:", err)
}
