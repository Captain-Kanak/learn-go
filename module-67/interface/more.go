package main

import "fmt"

// interface is a contract that defines a set of methods
type PaymentMethod interface {
	pay(amount float64)
}

// struct for bKash
type Bkash struct {
	apikey string
}

// constructor for bKash
func NewbKash(apikey string) *Bkash {
	return &Bkash{apikey}
}

// implementing interface methods for bKash
func (b *Bkash) pay(amount float64) {
	fmt.Printf("Paying %.2f taka from bKash", amount)
}

// struct for Nagad
type Nagad struct {
	apikey string
}

// constructor for Nagad
func NewNagad(apikey string) *Nagad {
	return &Nagad{apikey}
}

// implementing interface methods for Nagad
func (n *Nagad) pay(amount float64) {
	fmt.Printf("Paying %.2f taka from Nagad", amount)
}

// struct for PaymentService
type PaymentService struct {
	method PaymentMethod
}

// constructor for PaymentService
func NewPaymentService(method PaymentMethod) *PaymentService {
	return &PaymentService{method}
}

// implementing methods for PaymentService
func (p *PaymentService) checkout(amount float64) {
	p.method.pay(amount)
}

// struct for MockPaymentMethod
type MockPaymentMethod struct{}

func (m *MockPaymentMethod) pay(amount float64) {
	fmt.Printf("Paying %.2f taka from Mock Payment Method", amount)
}

func main() {
	// bkash := NewbKash("1234bKash")
	// nagad := NewNagad("1234nagad")
	mock := &MockPaymentMethod{}

	p := NewPaymentService(mock)
	// p = NewPaymentService(nagad)

	p.checkout(30.20)
}
