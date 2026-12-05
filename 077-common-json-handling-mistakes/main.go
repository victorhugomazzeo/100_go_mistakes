// Mistake #77: Common JSON-handling mistakes
//
//  1. An embedded time.Time brings its MarshalJSON method, so the whole struct
//     is marshaled as just the time. Use a named field instead.
//  2. time.Time holds a wall clock and a monotonic clock. JSON keeps only the
//     wall clock, so == fails after a round trip. Strip it with Truncate(0).
//  3. Unmarshaling into map[string]any turns every number into a float64.
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// eventEmbedded embeds time.Time with no field name, so it also gets the
// methods of time.Time, MarshalJSON included.
type eventEmbedded struct {
	ID        int
	time.Time // mistake: embedded time.Time
}

type event struct {
	ID   int
	Time time.Time // fix: named field
}

func main() {
	mistake1() // embedded time.Time
	fix1()

	mistake2() // time.Time holds a monotonic clock
	fix2()

	mistake3() // unmarshaling into map[string]any
	fix3()
}

func mistake1() {
	// The embedded field is set through its type name, Time.
	e := eventEmbedded{ID: 1, Time: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)}

	// json.Marshal first checks whether e has a MarshalJSON method. It does,
	// promoted from time.Time, so json.Marshal calls it instead of walking the
	// fields. That method only knows about the time, so ID is lost.
	b, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}

	// Prints just the date: "2026-12-05T10:00:00Z".
	fmt.Println("mistake1:", string(b))
}

func fix1() {
	e := event{ID: 1, Time: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)}
	b, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}
	fmt.Println("fix1:", string(b))
}

func mistake2() {
	// time.Now() holds two clocks: the wall clock (date and time) and the
	// monotonic clock, used to measure durations (m=+... when printed).
	e1 := event{ID: 1, Time: time.Now()}

	// JSON keeps only the wall clock. The monotonic clock is dropped.
	b, err := json.Marshal(e1)
	if err != nil {
		panic(err)
	}

	// e2 comes back with the same date and time, but no monotonic clock.
	var e2 event
	if err := json.Unmarshal(b, &e2); err != nil {
		panic(err)
	}

	// == compares every field, the monotonic clock included, so it prints
	// false even though both hold the same date and time.
	fmt.Println("mistake2:", e1 == e2)
}

func fix2() {
	e1 := event{ID: 1, Time: time.Now().Truncate(0)}
	b, err := json.Marshal(e1)
	if err != nil {
		panic(err)
	}

	var e2 event
	if err := json.Unmarshal(b, &e2); err != nil {
		panic(err)
	}

	fmt.Println("fix2:", e1 == e2)
}

func mistake3() {
	// JSON has a single number type. With no struct to say which Go type to
	// use, Unmarshal stores every number in the map as a float64.
	var m map[string]any
	err := json.Unmarshal([]byte(`{"id": 32, "name": "foo"}`), &m)
	if err != nil {
		panic(err)
	}

	// A type assertion only succeeds with the exact type in the box. The
	// value is a float64, not an int, so ok is false and id is 0.
	id, ok := m["id"].(int)

	// %T shows the type really stored in the map: float64.
	fmt.Printf("mistake3: id %v, ok %v, type %T\n", id, ok, m["id"])
}

func fix3() {
	var m map[string]any
	err := json.Unmarshal([]byte(`{"id": 32, "name": "foo"}`), &m)
	if err != nil {
		panic(err)
	}

	id, ok := m["id"].(float64)
	fmt.Printf("fix3: id %v, ok %v, type %T\n", int(id), ok, m["id"])
}
