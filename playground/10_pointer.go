package main

import "fmt"

func addOne(n *int) {
	*n = *n + 1
}

func main() {
	x := 10
	addOne(&x)
	fmt.Println(x) // 11

	var p *int
	fmt.Println(p == nil) // true
}