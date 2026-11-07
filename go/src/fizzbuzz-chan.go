// Fizzbuzz with channels

package main

import (
	"fmt"
)

func fizz(i int, c chan<- string) {
	if i%3 == 0 {
		c <- "fizz"
	} else {
		c <- ""
	}
}
func buzz(i int, c chan<- string) {
	if i%5 == 0 {
		c <- "buzz"
	} else {
		c <- ""
	}
}

func main() {
	fiz := make(chan string)
	buz := make(chan string)

	for i := 1; i <= 100; i++ {
		go fizz(i, fiz)
		go buzz(i, buz)
		t := "" + <-fiz + <-buz
		if len(t) > 0 {
			fmt.Println(t)
		} else {
			fmt.Println(i)
		}
	}
}
