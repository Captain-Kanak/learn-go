package main

import "fmt"

// func deffered(n int) {
// 	fmt.Println("I am from deffer:", n)
// }

/*
func example() int {
	n := 10

	// defer deffered(n)
	defer func() {
		fmt.Println("I am from defer:", n)
	}()

	fmt.Println("I am from example:", n)

	n += 100

	return n
}
*/

func example() int {
	n := 10

	defer func() {
		n += 200
		fmt.Println("I am from defer:", n)
	}()

	fmt.Println("I am from example:", n)

	n += 100

	return n
}

func namedExample() (result int) {
	result = 10

	defer func() {
		result += 200
		fmt.Println("I am from defer:", result)
	}()

	fmt.Println("I am from example:", result)

	result += 100

	return result
}

func main() {
	// fmt.Println("Defer")
	// defer fmt.Println("Defer")
	// fmt.Println("I am normal")

	fmt.Println("return result:", example())
	fmt.Println("==============================")
	fmt.Println("return result:", namedExample())
}
