// Fizzbuzz with channels

package main

import (
	"fmt"
)

func fizzbuzz(n int, msg string, i <-chan int, c chan<- string) {
	if (<-i)%n == 0 {
		c <- msg
	} else {
		c <- ""
	}
}

func main() {
	c := make(chan int)
	fiz := make(chan string)
	buz := make(chan string)

	for i := 1; i <= 100; i++ {
		go fizzbuzz(3, "fizz", c, fiz)
		go fizzbuzz(5, "buzz", c, buz)
		c <- i
		c <- i

		t := "" + <-fiz + <-buz
		if len(t) > 0 {
			fmt.Println(t)
		} else {
			fmt.Println(i)
		}
	}
}
