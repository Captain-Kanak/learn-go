package test

import "fmt"

// func init() {
// 	fmt.Println("I am from test package init function")
// }

// struct for MockPaymentMethod
type MockPaymentMethod struct{}

// implementing interface methods for MockPaymentMethod
func (m MockPaymentMethod) Pay(amount float64) {
	fmt.Printf("Paying %.2f taka from Mock Payment Method \n", amount)
}
