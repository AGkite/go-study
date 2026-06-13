package main

import "fmt"

type Person struct {
	Name string // 大写 = 包外可以访问
	age int // 小写 = 仅包内
}

func main() {
	p := Person{Name: "John", age: 20}
	fmt.Println(p.Name)

	// 指针访问
	ptr := &p
	ptr.Name = "Jane"
	p.Name = "Jim"
	fmt.Println(p.Name)
}