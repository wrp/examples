// Fizzbuzz with channels

package main

import (
	"fmt"
)

func fizzbuzz(i <-chan int, c chan<- any) {
	j := <-i
	v := ""
	if j%3 == 0 {
		v += "fizz"
	}
	if j%5 == 0 {
		v += "buzz"
	}
	if len(v) > 0 {
		c <- v
	} else {
		c <- struct{}{}
	}
}

func main() {
	c := make(chan int)
	o := make(chan any)

	for i := 1; i <= 100; i++ {
		go fizzbuzz(c, o)
		c <- i

		t := <-o
		switch s := t.(type) {
		case string:
			fmt.Println(s)
		case struct{}:
			fmt.Println(i)
		}
	}
}
