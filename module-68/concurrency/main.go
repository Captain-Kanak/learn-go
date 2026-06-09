package main

import (
	"fmt"
	"sync"
	"time"
)

var wg = sync.WaitGroup{}

var fileUrl string

func main() {
	fmt.Println("---------------- START ----------------")

	var startTime = time.Now()

	// go updateProfile()
	updateProfile()

	wg.Wait()

	// fmt.Println("profile is updating...")

	// go uploadFile("file1.txt")
	// go saveToDatabase(map[string]any{"id": 1, "name": "file1.txt"})
	// go sendEmail("jhon@mail.com")

	// time.Sleep(4 * time.Second)

	// fmt.Println("profile is updated...")

	fmt.Println("All task completed.")

	fmt.Printf("file url: %s\n", fileUrl)

	// var endTime = time.Now()
	// fmt.Printf("total time taken: %v\n", endTime.Sub(startTime))

	fmt.Printf("time taken: %v\n", time.Since(startTime))

	fmt.Println("---------------- END ----------------")
}

func updateProfile() {
	wg.Go(func() {
		uploadFile("file1.txt")
	})

	wg.Go(func() {
		saveToDatabase(map[string]any{"id": 1, "name": "file1.txt"})
	})

	wg.Go(func() {
		sendEmail("jhon@mail.com")
	})

}

func uploadFile(filename string) {
	// wg.Add(-1)
	// defer wg.Done()

	// isActive := true

	// if !isActive {
	// 	fmt.Printf("file is not active... %s\n", filename)
	// 	return
	// }

	// fmt.Println("update state", isActive)
	// return

	fmt.Printf("file is uploading... %s\n", filename)
	time.Sleep(3 * time.Second)
	fmt.Printf("file is uploaded... %s\n", filename)

	fileUrl = "https://example.com/file1.txt"

	// return "https://example.com/file1.txt"
}

func saveToDatabase(data map[string]any) {
	// wg.Add(-1)
	// defer wg.Done()

	fmt.Printf("data is saving... %s\n", data)
	time.Sleep(2 * time.Second)
	fmt.Printf("data is saved... %s\n", data)
}

func sendEmail(email string) {
	// wg.Add(-1)
	// defer wg.Done()

	fmt.Printf("email is sending... %s\n", email)
	time.Sleep(1 * time.Second)
	fmt.Printf("email is sent... %s\n", email)
}

// func testExecutionPriority() {
// 	// wg.Add(-1)
// 	// defer wg.Done()

// 	test := "test execution priority"

// 	fmt.Printf("n: %s\n", test)
// 	time.Sleep(1 * time.Second)
// 	fmt.Printf("n: %s\n", test)

// 	// return func() {}
// }
