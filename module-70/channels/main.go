package main

import (
	"fmt"
	"sync"
	"time"
)

var wg = sync.WaitGroup{}

func main() {
	fmt.Println("---------------- START ----------------")

	var startTime = time.Now()

	ch := make(chan string, 3)

	// wg.Go(func() {
	// 	uploadFile(ch, "test")
	// })

	go func() {
		fmt.Println("task 1")
		time.Sleep(1 * time.Second)

		ch <- "task 1 completed"
	}()

	go func() {
		fmt.Println("task 2")
		time.Sleep(2 * time.Second)

		ch <- "task 2 completed"
	}()

	go func() {
		fmt.Println("task 3")
		time.Sleep(3 * time.Second)

		ch <- "task 3 completed"
	}()

	for range 3 {
		data := <-ch
		fmt.Println(data)
	}

	// chData := <-ch
	// fmt.Println("chData", chData)

	fmt.Println("time taken:", time.Since(startTime))

	fmt.Println("---------------- END ----------------")
}

func uploadFile(ch chan string, filename string) {
	fmt.Printf("file is uploading... fileName: %s\n", filename)

	time.Sleep(3 * time.Second)

	fmt.Printf("file uploaded. fileName: %s\n", filename)

	fileUrl := "https//www.google.com"

	ch <- fileUrl
}
