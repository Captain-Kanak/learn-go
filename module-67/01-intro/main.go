package main

// "fmt" => this is a package of the standard library of Go
import "fmt"

// import path from "path" => JavaScript build in module

func main() {
	// Go caracteristics:
	// - statically typed
	// - garbage collected
	// - multi-threaded
	// - compiled to machine code
	// - open source
	// - free and open source
	// - package manager

	// * statically typed
	var name string
	name = "John Doe"

	// console.log(name) => JavaScript

	fmt.Println(name)
}
