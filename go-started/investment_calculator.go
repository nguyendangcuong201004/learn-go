package main

import (
	"fmt"
	"math"
)

const inflationRate = 2.5

func main() {
	var investmentAmount, years float64

	expectedReturnRate := 5.5

	// fmt.Print("Investment Amount: ")
	outputText("Investment Amount")
	fmt.Scan(&investmentAmount)

	fmt.Print("Years: ")
	fmt.Scan(&years)

	fmt.Print("Expected Return Rate: ")
	fmt.Scan(&expectedReturnRate)

	// futureValue := investmentAmount * math.Pow((1+expectedReturnRate/100), years)
	// furtureRealValue := futureValue / math.Pow((1+inflationRate/100), years)
	futureValue, furtureRealValue := calculateFutureValues(investmentAmount, expectedReturnRate, years)

	// formattedRV := fmt.Sprintf("Future Value: %.2f\n", futureValue)
	// formattedRealRV := fmt.Sprintf("Future Real Value: %.2f\n", furtureRealValue)
	// fmt.Print(formattedRV)
	// fmt.Print(formattedRealRV)
	fmt.Printf("Future Value: %.2f\nFuture Real Value: %.2f\n", futureValue, furtureRealValue)
	// fmt.Printf(`Future Value: %.2f
	// Future Real Value: %.2f`, futureValue, furtureRealValue)

}

func outputText(text string) {
	fmt.Printf("%s: ", text)
}

func calculateFutureValues(investmentAmount, expectedReturnRate, years float64) (float64, float64) {
	futureValue := investmentAmount * math.Pow((1+expectedReturnRate/100), years)
	furtureRealValue := futureValue / math.Pow((1+inflationRate/100), years)
	return futureValue, furtureRealValue
}
