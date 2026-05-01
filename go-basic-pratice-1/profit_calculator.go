package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	var revenue, expenses, tax_rate float64
	// fmt.Print("Revenue: ")
	printPlaceholder("Revenue")
	fmt.Scan(&revenue)

	// fmt.Print("Expenses: ")
	printPlaceholder("Expenses")
	fmt.Scan(&expenses)

	// fmt.Print("Tax Rate: ")
	printPlaceholder("Tax Rate")
	fmt.Scan(&tax_rate)

	if revenue <= 0 || expenses <= 0 || tax_rate <= 0 {
		err := errors.New("Invalid input. All input must be greater than 0.")
		panic(err)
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
