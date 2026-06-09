package main

import "fmt"

func main() {
	// name := "John Doe"
	// email := "R9oOw@example.com"
	// age := 26

	// fmt.Println("name:", name)
	// fmt.Println("email:", email)
	// fmt.Println("age:", age)

	// user1 := User{ // positional
	// 	"John Doe",
	// 	"R9oOw@example.com",
	// 	26,
	// }

	// fmt.Println(user1)

	// user := User{ // named - [key]: value pair
	// 	name:  "Jhon",
	// 	email: "jhon@mail.com",
	// 	age:   26,
	// }

	// fmt.Printf("details: %+v\n", user)

	// var user1 User

	// user1.name = "John Doe"
	// user1.email = "R9oOw@example.com"
	// user1.age = 26

	// fmt.Println(user1)

	// user2 := User{
	// 	name:  "jhon",
	// 	email: "jhon@mail.com",
	// 	age:   26,
	// 	info: AdditionalInfo{
	// 		phone:   "123456789",
	// 		address: "Main St 21",
	// 	},
	// }

	// user3 := User{
	// 	name:  "jhon",
	// 	email: "alex@mail.com",
	// 	age:   26,
	// 	info: AdditionalInfo{
	// 		phone:   "123456789",
	// 		address: "Main St 21",
	// 	},
	// }

	// fmt.Println(user3)
	// fmt.Printf("%+v", user3)

	// user1 := User{
	// 	name:       "John Doe",
	// 	age:        26,
	// 	isLoggedIn: false,
	// }

	// user1.greet = func() string {
	// 	if user1.isLoggedIn {
	// 		return fmt.Sprintf("Hello, %s, you are logged in and your age is %d", user1.name, user1.age)
	// 	}

	// 	return fmt.Sprintf("Good day, %s, you are not logged in", user1.name)
	// }

	// // fmt.Printf("%+v", user1)
	// // user1.greet(user1.name, user1.isLoggedIn, user1.age)
	// fmt.Println(user1.greet())

	// user2 := User{
	// 	name:       "Alex",
	// 	age:        26,
	// 	isLoggedIn: false,
	// }

	// user2.greet()

	user1 := User{
		name:       "John",
		age:        26,
		isLoggedIn: false,
	}

	// pointerUser := &user1

	fmt.Printf("%+v \n", user1)
	// user1.greet()
	// user1.login()
	// user1.login(&user1.isLoggedIn)
	user1.login()
	// pointerUser.login()
	fmt.Printf("%+v \n", user1)

}

func (u User) greet() {
	fmt.Println("Hello", u.name)
}

func (u *User) login() {
	fmt.Println("Login called")

	u.isLoggedIn = true
}

// func (u User) login(isLoggedIn *bool) {
// 	fmt.Println("Login called, isLoggedIn:", *isLoggedIn, "address of isLoggedIn:", isLoggedIn)

// 	*isLoggedIn = true
// }

// func (u User) login() {
// 	fmt.Println("Login called")

// 	u.isLoggedIn = true

// 	fmt.Printf("%+v \n", u)
// }

type User struct {
	name       string
	age        int
	isLoggedIn bool
}

// type User struct {
// 	name       string
// 	age        int
// 	isLoggedIn bool
// 	greet      func() string
// }

// type User struct {
// 	name  string
// 	email string
// 	age   int
// 	info  AdditionalInfo
// }

// type AdditionalInfo struct {
// 	phone   string
// 	address string
// }
