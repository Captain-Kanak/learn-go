package main

import "fmt"

func main() {
	// name := "John Doe"
	// var name string
	// name = "John Doe"

	// ideas := []string{"John Doe", "Jane Doe", "John Doe"}

	// for i := 0; i < len(ideas); i++ {
	// 	fmt.Println(ideas[i])
	// }

	// var numbers [5]int

	// numbers[0] = 1
	// numbers[1] = 2
	// numbers[2] = -3

	// fmt.Println(numbers)
	// fmt.Println("Length of numbers is:", len(numbers))
	// fmt.Println(numbers[2])

	// total elements: 5
	// 0 : 1
	// 1 : 2
	// 2 : -3
	// 5 :

	// for i := 0; i < len(numbers); i++ {
	// 	fmt.Println("Number at index", i, "is", numbers[i])
	// }

	// i := range 3
	// i - index

	// for i := range len(numbers) {
	// 	fmt.Println("Number at index", i, "is", numbers[i])
	// }

	// for i, value := range numbers {
	// 	fmt.Println("Number at index", i, "is", value)
	// }

	orders := [5]int{1, 2, 3, 4, 5}

	slice := orders[1:4] // take elements from index 1 to 3
	slice = orders[1:5]  // take elements from index 1 to 4

	fmt.Println(slice) // [2 3 4]
}
