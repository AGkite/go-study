package main

import (
	"errors"
	"fmt"
)

func findUser(id int) (string, error) {
	if id <= 0 {
		return "", errors.New("invalid id")
	}
	return "Alice", nil
}

func main() {
	name, err := findUser(2)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("user:", name)
}
