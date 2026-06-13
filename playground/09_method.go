package main

import "fmt"

type Person struct {
	name string
	age int
}

// 构造函数惯例：New + 类型名
func NewPerson(name string, age int) *Person {
	return &Person{name: name, age: age}
}

func (p *Person) SetName(name string) {
	p.name = name
}

func (p *Person) GetName() string {
	return p.name
}

func (p Person) SetName1(name string) {
	p.name = name
}

func main() {
	p := NewPerson("John", 20)
	fmt.Println(p.GetName())
	p.SetName("Jane")
	fmt.Println(p.GetName())
	p.SetName1("Jim")
	fmt.Println(p.GetName())
}