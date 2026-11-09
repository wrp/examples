package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
)

func compute(n int, c chan<- int, wg *sync.WaitGroup) {
	c <- n / 3 - 2
	wg.Done()
}


func main() {
	log.SetFlags(0)

	var wg sync.WaitGroup
	var rg sync.WaitGroup
	c := make(chan int)

	scanner := bufio.NewScanner(os.Stdin)
	rg.Add(1)
	go func() {
		sum := 0
		for i := range c {
			sum += i
		}
		fmt.Println(sum)
		rg.Done()
	}()

	for scanner.Scan() {
		wg.Add(1)
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("Error: malformed input %q: %v\n", line, err)
		}
		go compute(num, c, &wg)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading standard input: %v\n", err)
		os.Exit(1)
	}
	wg.Wait()
	close(c)
	rg.Wait()
}
