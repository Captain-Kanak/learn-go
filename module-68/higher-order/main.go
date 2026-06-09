package main

import "fmt"

// this is a higher order function
func calculate(a, b int, operation func(x, y int) int) int {
	return operation(a, b)
}

func multiplyBy(factor int) func(int) int {
	return func(x int) int {
		return factor * x
	}
}

func main() {

	// add := func(x, y int) int {
	// 	return x + y
	// }

	// fmt.Println(calculate(10, 20, add))

	double := multiplyBy(2)
	fmt.Println(double(10))
}
