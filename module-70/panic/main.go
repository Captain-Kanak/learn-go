package main

import (
	"fmt"
	"log"
)

func main() {
	// doSomething()
	// doAnotherThing()

	fmt.Println("main finished")
}

func doAnotherThing() {
	defer func() {
		fmt.Println("defer executed")

		if r := recover(); r != nil {
			fmt.Println("Recovered panic:", r)
		}
	}()

	log.Fatal("An error occurred!")
}

func doSomething() {
	defer func() {
		fmt.Println("defer executed")

		if r := recover(); r != nil {
			fmt.Println("Recovered panic:", r)
		}
	}()

	panic("Something went wrong!")
}
