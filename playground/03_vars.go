package main

import "fmt"

func main() {
	// 方式1：var 声明
	var age int = 20
	var name string = "Tom"

	// 方式2：类型推断
	city := "Beijing" // 短变量声明，只能在函数内用

	// 方式3：多变量
	var x, y = 1, 2
	a, b := 3, 4

	// 零值（未赋值时的默认值）
	var count int     // 0
	var ok bool       // false
	var s string      // ""
	fmt.Println(age, name, city, x, y, a, b, count, ok, s)

	// 类型转换必须显式（没有 Java 的隐式 widening 那么多）
	var i int = 42
	var f float64 = float64(i)
	fmt.Println(f)

}