package main

import "fmt"

// var name string = "Coffee Machine"

func makeCoffee() {
	fmt.Printf("Coffee machine is working....\n")
}

func main() {
	makeCoffee()

	// variable function
	var coffeeReady = func(coffeeType string) {
		fmt.Printf("Your %s coffee is ready! Enjoy your drink!\n", coffeeType)
	}

	coffeeReady("Latte")

	// IIFE - Immediately Invoked Function Expression
	func(coffeeType string) {
		fmt.Printf("Your %s coffee is ready! Enjoy your drink!\n", coffeeType)
	}("Espresso")
}
