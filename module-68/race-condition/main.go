package main

import (
	"fmt"
	"sync"
)

var wg sync.WaitGroup
var mu sync.Mutex

var counter int

func main() {
	fmt.Println("------------ START ------------")

	for range 10000 {
		wg.Go(increment)
	}

	wg.Wait()

	fmt.Println("Counter:", counter)

	fmt.Println("------------ END ------------")
}

func increment() {
	mu.Lock()
	defer mu.Unlock()

	counter++
}
