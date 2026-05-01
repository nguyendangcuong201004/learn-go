package main

import (
	"errors"
	"fmt"
	"os"
)

func getUserInput(infoText string) (float64, error) {
	var userInput float64
	fmt.Print(infoText)
	fmt.Scan(&userInput)

	if userInput <= 0 {
		return 0, errors.New("Value must be positive")
	}

	return userInput, nil

}

func main() {
	var revenue, expenses, tax_rate float64
	// fmt.Print("Revenue: ")
	// printPlaceholder("Revenue")
	// fmt.Scan(&revenue)

	revenue, err1 := getUserInput("Revenue: ")

	// fmt.Print("Expenses: ")
	// printPlaceholder("Expenses")
	// fmt.Scan(&expenses)

	expenses, err2 := getUserInput("Expenses: ")

	// fmt.Print("Tax Rate: ")
	// printPlaceholder("Tax Rate")
	// fmt.Scan(&tax_rate)

	tax_rate, err3 := getUserInput("Tax Rate: ")

	if err1 != nil || err2 != nil || err3 != nil {
		fmt.Println(err1)
		return
	}

	// EBT := revenue - expenses
	// profit := EBT * (1 - tax_rate)
	// ratio := EBT / profit

	EBT, profit, ratio := calculateProfit(revenue, expenses, tax_rate)

	fmt.Printf("Earnings Before Tax: %.1f \nProfit: %.1f \nRatio: %.3f \n", EBT, profit, ratio)
}

func printPlaceholder(text string) {
	fmt.Printf("%s: ", text)
}

func calculateProfit(revenue, expenses, tax_rate float64) (float64, float64, float64) {
	EBT := revenue - expenses
	profit := EBT * (1 - tax_rate)
	ratio := EBT / profit

	resultText := fmt.Sprintf("Earnings Before Tax: %.1f \nProfit: %.1f \nRatio: %.3f \n", EBT, profit, ratio)

	os.WriteFile("result.txt", []byte(resultText), 0644)

	return EBT, profit, ratio
}
