package main

import "fmt"

func print(data any) {
	strData, ok := data.(string)

	if ok {
		fmt.Println(strData)
	}

	intData, ok := data.(int)

	if ok {
		fmt.Println(intData)
	}

	arrData, ok := data.([]int)

	if ok {
		fmt.Println(arrData)
	}
}

func main() {
	// var data interface{}

	// data = "Hello"
	// print(data)

	// data = 10
	// print(data)

	print([]int{6, 7, 2, 9, 8})
	// print("Next Level")
}
