package main

import (
	"fmt"

	"example.com/structs/user"
)

func main() {
	firstName := getUserData("Your first name: ")
	lastName := getUserData("Your last name: ")
	birthDate := getUserData("Your  birthdate (DD/MM/YYYY): ")

	admin, err := user.NewAdmin("a@gmail.com", "123")

	admin.OutputUserDetail()
	admin.ClearUserName()

	user, err := user.New(firstName, lastName, birthDate)

	if err != nil {
		fmt.Println(err)
		return
	}

	user.OutputUserDetail()
	user.ClearUserName()
	user.OutputUserDetail()

}

func getUserData(promptText string) string {
	var input string
	fmt.Print(promptText)
	fmt.Scanln(&input)
	return input
}
