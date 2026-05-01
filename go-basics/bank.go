package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const accountBalanceFile = "balance.txt"

func writeBalanceToFile(balance float64) {
	balanceText := fmt.Sprint(balance)
	os.WriteFile("balance.txt", []byte(balanceText), 0644)
}

func getBalanceFromFile() (float64, error) {
	data, err := os.ReadFile(accountBalanceFile)

	if err != nil {
		return 1000, errors.New("Failed to file balance file.")
	}

	balanceText := string(data)
	balance, err := strconv.ParseFloat(balanceText, 64)

	if err != nil {
		return 1000, errors.New("Failed to parse from balance text to float value.")
	}

	return balance, nil
}

func main() {

	accountBalance, err := getBalanceFromFile()
	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("-----------------------------")
		panic("Can't continue, sorry.")
	}

	// for {
	// 	fmt.Println("============================")
	// 	fmt.Println("Welcome to Go Bank!")
	// 	fmt.Println("What do you want to do?")
	// 	fmt.Println("1. Check balance")
	// 	fmt.Println("2. Deposit money")
	// 	fmt.Println("3. Withdraw money")
	// 	fmt.Println("4. Exit")
	// 	fmt.Println("============================")

	// 	var choice int
	// 	fmt.Print("Your choice: ")
	// 	fmt.Scan(&choice)

	// 	// wantsCheckBalance := choice == 1

	// 	if choice == 1 {
	// 		fmt.Println("Your balance is:", accountBalance)
	// 	} else if choice == 2 {
	// 		fmt.Print("Your deposit: ")
	// 		var deposit float64
	// 		fmt.Scan(&deposit)

	// 		if deposit <= 0 {
	// 			fmt.Println("Invalid amount. Must be greater than 0.")
	// 			continue
	// 		}

	// 		accountBalance += deposit
	// 		fmt.Println("Balance updated! New amount:", accountBalance)
	// 	} else if choice == 3 {
	// 		fmt.Print("Your withdraw: ")
	// 		var withdraw float64
	// 		fmt.Scan(&withdraw)

	// 		if withdraw <= 0 {
	// 			fmt.Println("Invalid amount. Must be greater than 0.")
	// 			continue
	// 		}

	// 		if withdraw > accountBalance {
	// 			fmt.Println("Invalid amount. You can't withdraw more than you have.")
	// 		} else {
	// 			accountBalance -= withdraw
	// 			fmt.Println("Balance updated! New amount:", accountBalance)
	// 		}
	// 	} else {
	// 		fmt.Println("Goodbye!")
	// 		break
	// 	}
	// }

	for {
		fmt.Println("============================")
		fmt.Println("Welcome to Go Bank!")
		fmt.Println("What do you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")
		fmt.Println("============================")

		var choice int
		fmt.Print("Your choice: ")
		fmt.Scan(&choice)

		// wantsCheckBalance := choice == 1

		switch choice {
		case 1:
			fmt.Println("Your balance is:", accountBalance)
		case 2:
			fmt.Print("Your deposit: ")
			var deposit float64
			fmt.Scan(&deposit)

			if deposit <= 0 {
				fmt.Println("Invalid amount. Must be greater than 0.")
				continue
			}

			accountBalance += deposit
			fmt.Println("Balance updated! New amount:", accountBalance)
			writeBalanceToFile(accountBalance)
		case 3:
			fmt.Print("Your withdraw: ")
			var withdraw float64
			fmt.Scan(&withdraw)

			if withdraw <= 0 {
				fmt.Println("Invalid amount. Must be greater than 0.")
				continue
			}

			if withdraw > accountBalance {
				fmt.Println("Invalid amount. You can't withdraw more than you have.")
			} else {
				accountBalance -= withdraw
				fmt.Println("Balance updated! New amount:", accountBalance)
				writeBalanceToFile(accountBalance)
			}
		default:
			fmt.Println("Goodbye!")
			fmt.Println("Thanks for choosing our Bank!")
			return
		}
	}

	// fmt.Println("Thanks for choosing our Bank!")
}
