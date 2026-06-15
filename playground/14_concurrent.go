package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Println("worker", n)
		}(i) // 注意： 要把 i 作为参数传入，避免闭包陷阱
	}

	wg.Wait()
	fmt.Println("done")
}