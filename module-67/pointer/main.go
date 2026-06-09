package main

import "fmt"

func changeValue(x int) {
	x = 20
}

func main() {
	// a := 10
	// b := &a
	// // b = 20
	// a = 20

	// fmt.Println("a:", a)
	// fmt.Println("b:", *b)
	// fmt.Println(&a)

	x := 10
	changeValue(x)
	fmt.Println(x)
}
