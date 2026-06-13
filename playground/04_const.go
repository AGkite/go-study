package main

import "fmt"

const Pi = 3.14159

// iota: 常量组内自增枚举（Java 没有直接等价，类似 enum 序号）
const (
	Sunday = iota // 0
	Monday
	Tuesday
)

func main() {
	fmt.Println(Pi, Sunday, Monday, Tuesday)
}