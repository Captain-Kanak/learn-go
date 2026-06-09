package payment

import "fmt"

// func init() {
// 	fmt.Println("I am from payment package init function")
// }

// interface is a contract that defines a set of methods
type paymentMethod interface {
	Pay(amount float64)
}

// struct for bKash
type bkash struct {
	apikey string
}

// constructor for bKash
func NewbKash(apikey string) *bkash {
	return &bkash{apikey}
}

// implementing interface methods for bKash
func (b *bkash) Pay(amount float64) {
	fmt.Printf("Paying %.2f taka from bKash \n", amount)
}

// struct for Nagad
type nagad struct {
	apikey string
}

// constructor for Nagad
func NewNagad(apikey string) *nagad {
	return &nagad{apikey}
}

// implementing interface methods for Nagad
func (n *nagad) Pay(amount float64) {
	fmt.Printf("Paying %.2f taka from Nagad \n", amount)
}

// struct for PaymentService
type paymentService struct {
	method paymentMethod
}

// constructor for PaymentService
func NewPaymentService(method paymentMethod) *paymentService {
	return &paymentService{method}
}

// implementing methods for PaymentService
func (p *paymentService) Checkout(amount float64) {
	p.method.Pay(amount)
}
