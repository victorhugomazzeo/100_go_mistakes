// Mistake #66: Not using nil channels
//
// A closed channel is always ready in a select, so a loop that only flags it
// as closed keeps picking it and spins. Setting it to nil removes the case.
package main

import (
	"fmt"
	"time"
)

func main() {
	mistake()
	fix()
}

// sources returns two channels to merge: ch1 sends 1 and closes right away;
// ch2 sends 2 and 3, waiting 10ms before each, and then closes.
func sources() (<-chan int, <-chan int) {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		ch1 <- 1
		close(ch1)
	}()

	go func() {
		for _, v := range []int{2, 3} {
			time.Sleep(10 * time.Millisecond)
			ch2 <- v
		}
		close(ch2)
	}()

	return ch1, ch2
}

func mergeMistake(ch1, ch2 <-chan int) ([]int, int) {
	flag1, flag2 := false, false
	counter := 0
	var values []int

	for !flag1 || !flag2 {
		counter++

		select {
		case v, open := <-ch1:
			if !open {
				flag1 = true
				break
			}
			values = append(values, v)
		case v, open := <-ch2:
			if !open {
				flag2 = true
				break
			}
			values = append(values, v)
		}

	}

	return values, counter
}

func mergeFix(ch1, ch2 <-chan int) ([]int, int) {
	counter := 0
	var values []int

	for ch1 != nil || ch2 != nil {
		counter++

		select {
		case v, open := <-ch1:
			if !open {
				ch1 = nil
				break
			}
			values = append(values, v)
		case v, open := <-ch2:
			if !open {
				ch2 = nil
				break
			}
			values = append(values, v)
		}

	}

	return values, counter
}

func mistake() {
	ch1, ch2 := sources()
	v, n := mergeMistake(ch1, ch2)
	fmt.Printf("mistake: values %v, loops %d\n", v, n)
}

func fix() {
	ch1, ch2 := sources()
	v, n := mergeFix(ch1, ch2)
	fmt.Printf("fix: values %v, loops %d\n", v, n)
}
