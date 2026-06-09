package main

import "fmt"

func sum(numbers []int) int {
	total := 0

	for i := range numbers {
		total += numbers[i]
	}

	return total
}

func coffeeMachine(coffeeType string, quantity int, breakPoint int) {
	for i := 1; i <= quantity; i++ {
		if i%2 == 0 {
			continue
		}

		if i >= breakPoint {
			fmt.Println("Coffee machine stopped for a break.")
			break
		}

		fmt.Printf("Dispensing %s coffee #%d\n", coffeeType, i)
	}
}

func main() {
	// numbers := []int{1, 2, 3, 4, 5}
	// result := sum(numbers)
	// fmt.Printf("The sum of the numbers is: %d\n", result)

	coffeeMachine("Espresso", 20, 14)
}
