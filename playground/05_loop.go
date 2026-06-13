package main

import "fmt"

func main() {
	// 经典三段式
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}

	// 当 while 用
	n := 3
	for n > 0 {
		fmt.Println(n)
		n--
	}

	// range 遍历
	words := []string{"go", "java"}
	for index, value := range words {
		fmt.Println(index, value)
	}

	// switch
	switch day := 2; day {
	case 1:
		fmt.Println("Mon")
	case 2, 3:
		fmt.Println("Tue or Wed")
		day += 2
	default:
		fmt.Println("Other")
	}
}