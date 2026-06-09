package main

import (
	"fmt"
	"learngo/payment"
	"learngo/test"
	// "github.com/fatih/color"
)

func main() {
	amount := 20.50

	// bkash := payment.NewbKash("1234bKash")
	// nagad := payment.NewNagad("1234nagad")
	mock := test.MockPaymentMethod{}

	p := payment.NewPaymentService(mock)
	p.Checkout(amount)

	// color.Cyan("Prints text in cyan.")
	// color.BgRGB(255, 128, 0).Println("background orange")
	// color.BgRGB(230, 42, 42).Println("background red")

	fmt.Println("I am in main function")

}

// func init() {
// 	fmt.Println("Initializing db...")
// }

// func testPrint() {
// 	fmt.Println("I am from testPrint function")
// }
