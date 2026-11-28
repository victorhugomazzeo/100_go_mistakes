// Mistake #65: Not using notification channels
//
// A chan bool used only as a signal is ambiguous: what would false mean?
// When the signal carries no data, use chan struct{}, which takes zero bytes.
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	mistake()
	fix()
}

func mistake() {
	finished := make(chan bool)

	go func() {
		close(finished)
	}()

	// A closed chan bool returns false, the zero value: the receiver cannot
	// tell "someone sent false" from "the channel was closed".
	v := <-finished

	fmt.Printf("mistake: received %v (size of %d bytes)\n", v, unsafe.Sizeof(v))
}

func fix() {
	finished := make(chan struct{})

	go func() {
		close(finished)
	}()

	v := <-finished

	fmt.Printf("fix: received %v (size of %d bytes)\n", v, unsafe.Sizeof(v))
}
