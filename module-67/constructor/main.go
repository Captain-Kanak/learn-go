package main

import "fmt"

func main() {
	// user1 := User{
	// 	name:  "John Doe",
	// 	email: "R9oOw@example.com",
	// 	age:   26,
	// }

	// fmt.Println(user1)
	// fmt.Printf("%+v", user1)

	newUser := func(name string, email string, age int, role string) User {
		return User{
			name:  name,
			email: email,
			age:   age,
			role:  role,
		}
	}

	fmt.Print(newUser("John Doe", "R9oOw@example.com", 26, "Admin"))
}

type User struct {
	name  string
	email string
	age   int
	role  string
}
