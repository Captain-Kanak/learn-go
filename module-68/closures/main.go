package main

import "fmt"

func multiplyBy(factor int) func(int) int {
	return func(x int) int {
		return factor * x
	}
}

// Closures
func outer(n int) func() {
	var sum int

	return func() {
		sum += n
		fmt.Println(sum)
	}
}

func main() {
	// fmt.Println("Closures...")

	// Closures:
	// - closures is mechanism / technique
	// - closures is a way to alive value of a variable in a function scope
	// - parent function can store the value of a variable for child function

	// double := multiplyBy(2)
	// fmt.Println(double(10))

	result := outer(1)
	result()
	result()
	result()
	result()
}
