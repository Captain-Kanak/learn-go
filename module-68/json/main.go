package main

import (
	"encoding/json"
	"fmt"
)

type person struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Age     int    `json:"age"`
	IsAdmin bool   `json:"-"`
}

func main() {

	p := person{
		Name:    "john",
		Email:   "john@gmail.com",
		Age:     26,
		IsAdmin: true,
	}

	rawJson, err := json.Marshal(p)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("raw json:", string(rawJson))

	var p2 person

	jsonText := `{"name":"john","email":"john@gmail.com","age":26}`

	error := json.Unmarshal([]byte(jsonText), &p2)

	if error != nil {
		fmt.Println(error)
	}

	// fmt.Println("unmarshaled person:", p2)
	fmt.Printf("unmarshaled person struct: %+v\n", p2)

}
