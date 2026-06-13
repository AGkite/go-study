package main

import (
	"fmt"
	"encoding/json"
	"private/example"
)

func main() {
	p := example.NewPerson("John", 20)
	fmt.Println(p.GetName())
	// fmt.Println(example.getPersonAge(p))
	data, err := json.Marshal(p)
	if err != nil {
		fmt.Println("json marshal failed, err:", err)
	}
	fmt.Println("json marshal success, data:", string(data))
	fmt.Println(json.Unmarshal(data, &p))
}