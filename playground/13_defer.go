package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	f, err := os.Open("playground/01_hello.go")
	if err != nil {
		fmt.Println("error:", err)
	}
	defer f.Close()
	defer fmt.Println("1")
	defer fmt.Println("2")
	defer fmt.Println("3")
	content, err :=io.ReadAll(f)
	if err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println(content)
	fmt.Println(string(content))
}