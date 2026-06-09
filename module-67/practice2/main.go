package main

import "fmt"

func main() {
	// process(greet, "John")

	// add := func(x, y int) int {
	// 	return x + y
	// }

	// minus := func(x, y int) int {
	// 	return x - y
	// }

	// addResult := calculate(10, 20, add)
	// minusResult := calculate(20, 10, minus)

	// fmt.Println(addResult)
	// fmt.Println(minusResult)

}

func process(callback func(string), name string) {
	callback(name)
}

func greet(name string) {
	fmt.Printf("Hello %s \n", name)
}

func calculate(a, b int, operation func(x, y int) int) int {
	return operation(a, b)
}
