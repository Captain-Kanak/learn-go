package main

import "fmt"

func main() {
	displayMenu := func() {
		fmt.Println("# Welcome to Grade Calculator")
		fmt.Println("[1] Calculate Grade")
		fmt.Println("[2] Check pass/fail status")
		fmt.Println("[3] Exit")
		fmt.Print("Enter your choice: ")
	}

	var choice int
	var score int
	running := true

	for running {
		displayMenu()

		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Print("Enter your score (0-100): ")
			fmt.Scan(&score)

			result := calculateGrade(score)

			if result == "Invalid score" {
				fmt.Println("Choose a valid score 0-100")
			}

			fmt.Printf("Your score is %d and your grade is %s.\n", score, result)

		case 2:
			fmt.Print("Enter your score (0-100): ")
			fmt.Scan(&score)

			result := checkPassFail(score)

			if result == "Invalid score" {
				fmt.Println("Choose a valid score 0-100")
			}

			fmt.Printf("Your score is %d and your status is %s.\n", score, result)

		case 3:
			fmt.Println("Exited")
			running = false

		default:
			fmt.Println("Choose a valid option")
		}
	}
}

func calculateGrade(score int) string {
	if score >= 90 && score <= 100 {
		return "A+"
	} else if score >= 80 {
		return "A"
	} else if score >= 70 {
		return "B"
	} else if score >= 60 {
		return "C"
	} else if score >= 50 {
		return "D"
	} else if score >= 33 {
		return "E"
	} else if score >= 0 {
		return "F"
	} else {
		return "Invalid score"
	}
}

func checkPassFail(score int) string {
	if score >= 33 {
		return "Pass"
	} else if score >= 0 {
		return "Fail"
	} else {
		return "Invalid score"
	}
}
