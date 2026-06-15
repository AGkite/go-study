package main

import (
	"fmt"
	// "sync"
)
func main() {
	// var wg sync.WaitGroup
	ch := make(chan string, 1)

	// wg.Add(1)
	go func() {
		// defer wg.Done()
		for msg := range ch {
			fmt.Println("received:", msg)
		}
	}()

	ch <- "hello1"
	ch <- "hello2"
	ch <- "hello3"
	// close(ch)

	// wg.Wait()
	fmt.Println("done")

}