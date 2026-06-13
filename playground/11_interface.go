package main

import "fmt"

// 定义接口
type Speaker interface {
	Speak() string
}

type Dog struct{}
type Cat struct{}

func (Dog) Speak() string { return "Woof" }
func (Cat) Speak() string { return "Meow" }

func say(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	say(Dog{})
	say(Cat{})
	say(new(Dog))
}