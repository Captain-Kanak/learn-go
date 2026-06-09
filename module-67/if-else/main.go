package main

import "fmt"

func doSomething() error {
	return fmt.Errorf("something went wrong")
}

func main() {

	// if score := 75; score >= 80 {
	// 	fmt.Printf("Your scrore is %d and your grade is A+.\n", score)
	// } else if score >= 70 {
	// 	fmt.Printf("Your score is %d and your grade is A.\n", score)
	// } else {
	// 	fmt.Printf("Your score is %d and your grade is F.\n", score)
	// }

	// if error := doSomething(); error != nil {
	// 	fmt.Printf("Error: %s\n", error.Error())
	// }

	day := "sat"

	// tagged switch
	switch day {
	case "fri", "sat":
		fmt.Println("Off Day!")
	case "sun", "mon", "tue", "wed", "thu":
		fmt.Println("Work Day!")
	}

	score := 75

	// switch without condition
	switch {
	case day == "fri" || day == "sat":
		fmt.Println("Off Day!")
	case day == "sun" && score >= 60:
		fmt.Println("Off Day!")
	case day == "mon" || day == "tue" || day == "wed" || day == "thu":
		fmt.Println("Work Day!")
	default:
		fmt.Println("Work Day!")
	}
}
