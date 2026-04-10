package kayvee

import "fmt"

func Login() {
	isAuthenticated := false
	userRole := ""
	inputUsername := "testuser"
	inputPassword := "pass123"

	if inputUsername == "testuser" {
		if inputPassword == "pass123 " {
			isAuthenticated = true
			userRole = "Admin"
			fmt.Println("Successful login")
		}
	}

	fmt.Println("\n---Another attempt---")
	if isAuthenticated {
		fmt.Printf("welcome, %s!", userRole)
	} else {
		fmt.Println("Welcome, User!")
	}
	fmt.Println("Invalid credentials")
}
