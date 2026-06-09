package main

import "fmt"

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

type OfficeStatus string

const (
	Open       OfficeStatus = "open"
	HalfOpen   OfficeStatus = "half open"
	Closed     OfficeStatus = "closed"
	InvalidDay OfficeStatus = "invalid day"
)

func gerWorkDayStatus(day Weekday) string {
	switch day {
	case Sunday, Monday, Tuesday, Wednesday:
		return "office is open"

	case Thursday:
		return "office is half open"

	case Friday, Saturday:
		return "office is closed"

	default:
		return "invalid day"
	}
}

func main() {
	// fmt.Println("enums")

	fmt.Println(gerWorkDayStatus(Saturday))

}
