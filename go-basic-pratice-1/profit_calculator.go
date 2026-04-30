package main

import "fmt"

func main() {
	var revenue, expenses, tax_rate float64
	fmt.Print("Revenue: ")
	fmt.Scan(&revenue)

	fmt.Print("Expenses: ")
	fmt.Scan(&expenses)

	fmt.Print("Tax Rate: ")
	fmt.Scan(&tax_rate)

	EBT := revenue - expenses
	profit := EBT * (1 - tax_rate)
	ratio := EBT / profit

	fmt.Printf("Earnings Before Tax: %v \nProfit: %v \nRatio: %v \n", EBT, profit, ratio)
}
