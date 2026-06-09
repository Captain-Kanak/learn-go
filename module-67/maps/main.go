package main

import "fmt"

func main() {
	// myMap := make(map[int]string)

	// myMap[1] = "one"
	// myMap[2] = "two"
	// myMap[3] = "three"

	// fmt.Println(myMap)
	// fmt.Println(myMap[1])
	// fmt.Println(myMap[2])
	// fmt.Println(myMap[3])

	// myMap := map[string]string{
	// 	"name":  "Kanak",
	// 	"email": "R9oOw@example.com",
	// 	"age":   "26",
	// }

	// delete(myMap, "age")

	myMap := map[string]User{
		"data": {
			name:  "Kanak",
			email: "R9oOw@example.com",
			age:   26,
			phone: "1234567890",
		},
	}

	fmt.Println(myMap)

}

type User struct {
	name  string
	email string
	age   int
	phone string
}
