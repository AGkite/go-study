package main

import "fmt"

// 多返回值（Java 没有原生支持，通常用 Pair 或对象）
func divide(a int, b int) (int, int) {
	quotient := a / b
	remainder := a % b
	return quotient, remainder
}

// 命名返回值
func rectArea(w int, h int) (area int) {
	area = w * h
	return // 裸 return，返回 area
}

// 可变参数（类似 Java String... args）
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	q, r := divide(10, 3)
	fmt.Println(q, r)

	fmt.Println(rectArea(4, 5))
	fmt.Println(sum(1, 2, 3, 4))
}