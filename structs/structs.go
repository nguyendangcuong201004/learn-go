package main

import (
	"errors"
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	birthDate string
	createdAi time.Time
}

func newUser(firstName, lastName, birthDate string) (*User, error) {
	if firstName == "" || lastName == "" || birthDate == "" {
		return nil, errors.New("First name, last name and birthdate are required!")
	}

	return &User{
		firstName: firstName,
		lastName:  lastName,
		birthDate: birthDate,
		createdAi: time.Now(),
	}, nil
}

// Method of structs
func (user User) outputUserDetail() {
	fmt.Println(user.firstName, user.lastName, user.birthDate)
}

func (user *User) clearUserName() {
	user.firstName = ""
	user.lastName = ""
}

func main() {
	firstName := getUserData("Your first name: ")
	lastName := getUserData("Your last name: ")
	birthDate := getUserData("Your  birthdate (DD/MM/YYYY): ")

	user, err := newUser(firstName, lastName, birthDate)

	if err != nil {
		fmt.Println(err)
		return
	}

	user.outputUserDetail()
	user.clearUserName()
	user.outputUserDetail()

}

func getUserData(promptText string) string {
	var input string
	fmt.Print(promptText)
	fmt.Scanln(&input)
	return input
}
