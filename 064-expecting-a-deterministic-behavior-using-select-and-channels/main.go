// Mistake #64: Expecting a deterministic behavior using select and channels
//
// When several select cases are ready, Go picks one at random, not the first.
// Don't rely on case order: drain the messages before handling a disconnect.
package main

import "fmt"

func main() {
	mistake()
	fix()
}

// runProducer plays the producer: it starts the given consumer (consume),
// sends 10 messages and then the disconnect signal, and returns how many
// messages the consumer read.
func runProducer(consume func(<-chan int, <-chan struct{}) int) int {
	// Message channel with a buffer of 10: a box that holds up to 10
	// messages. While there is room, the producer drops a message and moves on
	// without waiting for the consumer to take it. If the box is full, the
	// producer blocks on the send until the consumer takes one. That never
	// happens here: the box holds 10 and the producer sends 10.
	messageCh := make(chan int, 10)

	// Disconnect channel, unbuffered: the sender blocks until the consumer
	// receives the signal.
	disconnectCh := make(chan struct{})

	// Channel the consumer uses to send back how many messages it read, since
	// a goroutine cannot return a value to the code that started it.
	result := make(chan int)

	// Starts the consumer in a goroutine. From here on, it and the producer
	// (the rest of this function) run at the same time: the consumer takes
	// messages out of the box as they arrive, without waiting for all 10.
	go func() { result <- consume(messageCh, disconnectCh) }()

	// The producer puts the 10 messages in the box. Since all 10 fit, it does
	// not wait for the consumer and finishes this loop almost immediately.
	for i := range 10 {
		messageCh <- i
	}

	// The producer sends the "no more messages, you can disconnect" signal and
	// waits for the consumer to receive it. At this point there may still be
	// messages in the box: that is when the consumer's select has two ready
	// cases and picks one at random.
	disconnectCh <- struct{}{}

	// Waits for the consumer to finish and returns how many messages it read.
	return <-result
}

// The mistake (what the developer got wrong): they assumed select follows
// the order. Their reasoning:
//   - "The messages were sent before the disconnect signal."
//   - "The case <-messageCh is written first."
//   - "So select will take the messages first."
func consumeMistake(messageCh <-chan int, disconnectCh <-chan struct{}) int {
	received := 0

	for {
		select {
		case <-messageCh:
			received++
		case <-disconnectCh:
			return received
		}
	}
}

// The fix: don't rely on select order. When the disconnect signal arrives, the
// consumer does not return right away: it drains the box first and only then
// returns. No matter which case the random pick chose, no message is lost.
func consumeFix(messageCh <-chan int, disconnectCh <-chan struct{}) int {
	received := 0

	for {
		// Before the signal: works like consumeMistake, one message per
		// iteration. No default: if nothing is ready, it waits.
		select {
		case <-messageCh:
			received++
		case <-disconnectCh:
			// The signal arrived. The producer put every message in the box
			// before signaling, so no new one will come. Only the leftovers
			// remain to be read.
			for {
				select {
				case <-messageCh:
					// There is still a message in the box: read and count it.
					received++
				default:
					// Empty box: default runs because no case is ready.
					// Now it is safe to return.
					return received
				}
			}
		}
	}
}

func mistake() {
	var results []int

	for range 10 {
		results = append(results, runProducer(consumeMistake))
	}

	fmt.Printf("mistake: received: %v\n", results)
}

func fix() {
	var results []int

	for range 10 {
		results = append(results, runProducer(consumeFix))
	}

	fmt.Printf("fix: received: %v\n", results)
}
