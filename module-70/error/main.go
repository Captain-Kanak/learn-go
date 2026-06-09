package main

import (
	"errors"
	"fmt"
	"sync"
)

var wg sync.WaitGroup
var mu sync.Mutex

func main() {
	fmt.Println("----------- START -----------")

	score := 15

	result, err := divide(10, 0)

	if err != nil {
		fmt.Println("Error:", err.Error())
	}

	fmt.Println("Result:", result)

	total := score + result

	fmt.Println("total score:", total)

	fmt.Println("----------- END -----------")
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("Can't divided by zero.")
	}

	return a / b, nil
}
