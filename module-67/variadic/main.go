package main

import "fmt"

func add(numbers ...int) int {
	var total int

	for _, number := range numbers {
		total += number
	}

	return total
}

func greet(prefix string, names ...string) {
	for _, name := range names {
		fmt.Println(prefix, name)
	}
}

func main() {
	// sum := add(10, 20, 30, 40)
	// fmt.Println("total is:", sum)

	names := []string{"Dulu", "Tarek", "Salahuddin", "Jamal", "Kamal", "Abul"}

	greet("Congratulations", names...)

}

// variadic function
// function with flexible number of arguments
// must be the last argument
// internally it is a slice
