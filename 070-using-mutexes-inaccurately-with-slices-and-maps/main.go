// Mistake #70: Using mutexes inaccurately with slices and maps
//
// Assigning a map or a slice copies only a reference to the same data, so
// using it after the unlock is unprotected. Copy the data itself (maps.Clone)
// while holding the lock, or keep all the work inside the lock.
package main

import (
	"fmt"
	"maps"
	"sync"
)

func main() {
	mistake()
	fix()
}

// Cache holds customer balances by id, protected by mu.
type Cache struct {
	mu       sync.RWMutex
	balances map[string]float64
}

// AddBalance sets the balance of a customer, holding the write lock.
func (c *Cache) AddBalance(id string, balance float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.balances[id] = balance
}

// BalancesMistake looks like it returns a copy taken under the lock, but a
// map variable holds only a pointer to the map's data. balances points to
// the same data as c.balances, so the lock protected copying a pointer, not
// the data. Whoever uses the result after RUnlock reads it unprotected.
func (c *Cache) BalancesMistake() map[string]float64 {
	c.mu.RLock()
	balances := c.balances // copies the pointer, not the entries
	c.mu.RUnlock()

	return balances
}

// BalancesFix returns a real copy: maps.Clone creates a new map with its own
// data and copies every entry into it. The copy happens while holding the
// read lock, so no write can happen in the middle of it. After RUnlock, the
// caller owns data that nobody else touches, so it needs no lock.
func (c *Cache) BalancesFix() map[string]float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return maps.Clone(c.balances) // copies the entries, not just the pointer
}

func mistake() {
	c := &Cache{balances: map[string]float64{
		"a": 1,
		"b": 3,
	}}

	// The snapshot is taken before "c" exists...
	snapshot := c.BalancesMistake()

	// ...but writing to the cache changes the snapshot too, because both
	// point to the same data. With this write in another goroutine, reading
	// the snapshot would be a data race.
	c.AddBalance("c", 100)
	fmt.Println("mistake: snapshot", snapshot)
}

func fix() {
	c := &Cache{balances: map[string]float64{
		"a": 1,
		"b": 3,
	}}

	// The snapshot is taken before "c" exists...
	snapshot := c.BalancesFix()

	// ...and writing to the cache no longer changes it: the snapshot has its
	// own data. Reading it while another goroutine writes is safe.
	c.AddBalance("c", 100)
	fmt.Println("fix: snapshot", snapshot)
}
