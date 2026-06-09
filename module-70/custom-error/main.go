package main

import (
	"fmt"
)

type CustomResult struct {
	success bool
	message string
	code    int
}

func (e *CustomResult) Error() string {
	return e.message
}

func main() {
	handleLogin()

	fmt.Println("program ended.")
}

func handleLogin() {
	result, err := login("1234")
	// result, err := login("wrong_password")

	if err != nil {
		// customErr, ok := err.(*CustomError)

		if customErr, ok := err.(*CustomResult); ok {
			fmt.Println("success:", customErr.success)
			fmt.Println("message:", customErr.message)
			fmt.Println("code:", customErr.code)
		} else {
			fmt.Println("An unexpected error occurred:", err.Error())
		}
	} else {
		fmt.Println("success:", result.success)
		fmt.Println("message:", result.message)
		fmt.Println("code:", result.code)
	}
}

func login(password string) (CustomResult, error) {
	currentPassword := "1234"

	if password != currentPassword {
		return CustomResult{}, &CustomResult{
			success: false,
			message: "Invalid password",
			code:    401,
		}

		// return errors.New("Invalid password")
		// return fmt.Errorf("Invalid password")
	}

	return CustomResult{
		success: true,
		message: "Login successful",
		code:    200,
	}, nil
}
