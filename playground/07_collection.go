package main

import "fmt"

func main() {
	// 数组: 定长
	var arr [3]int = [3]int{1, 2, 3}
	part1 := arr[1:3]
	fmt.Println(part1)

	// 切片： 常用
	s := []int{10, 20, 30}
	s = append(s, 40) // 追加

	// 切一段
	part2 := s[1:3] // [20, 30]
	fmt.Println(part2)

	// map
	m := map[string]int{
		"apple": 5,
		"banana": 3,
	}
	m["orange"] = 8
	value, ok := m["apple"] // ok 表示 key 是否存在
	fmt.Println(arr, s, part1, part2, m, value, ok)
}