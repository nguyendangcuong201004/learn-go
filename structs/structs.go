package main

import (
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	birthDate string
	createdAi time.Time
}

func main() {
	firstName := getUserData("Your first name: ")
	lastName := getUserData("Your last name: ")
	birthDate := getUserData("Your  birthdate (DD/MM/YYYY): ")

	user := User{
		firstName: firstName,
		lastName:  lastName,
		birthDate: birthDate,
		createdAi: time.Now(),
	}

	outputUserDetail(&user)

}

func outputUserDetail(user *User) {
	fmt.Println(user.firstName, user.lastName, user.birthDate)
}

func getUserData(promptText string) string {
	var input string
	fmt.Print(promptText)
	fmt.Scan(&input)
	return input
}
