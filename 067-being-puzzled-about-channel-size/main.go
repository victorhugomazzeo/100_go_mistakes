// Mistake #67: Being puzzled about channel size
//
// Only an unbuffered channel guarantees the receiver got the message when the
// send returns. If you need a buffer, default to 1 and justify any other size.
package main

import (
	"fmt"
	"time"
)

func main() {
	mistake()
	fix()
}

// consume reads every message from ch, taking 1ms per message, until ch is
// closed.
func consume(ch <-chan int) {
	for range ch {
		time.Sleep(time.Millisecond)
	}
}

func mistake() {
	ch := make(chan int, 10)

	go consume(ch)

	for i := range 5 {
		ch <- i
	}

	close(ch)

	fmt.Printf("mistake: producer done, %d messages not received yet\n", len(ch))
}

func fix() {
	ch := make(chan int)

	go consume(ch)

	for i := range 5 {
		ch <- i
	}

	close(ch)

	fmt.Printf("fix: producer done, %d messages not received yet\n", len(ch))
}
