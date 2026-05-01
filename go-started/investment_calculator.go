package main

import (
	"fmt"
	"math"
)

func main() {

	const inflationRate = 2.5
	var investmentAmount, years float64

	expectedReturnRate := 5.5

	fmt.Print("Investment Amount: ")
	fmt.Scan(&investmentAmount)

	fmt.Print("Years: ")
	fmt.Scan(&years)

	fmt.Print("Expected Return Rate: ")
	fmt.Scan(&expectedReturnRate)

	futureValue := investmentAmount * math.Pow((1+expectedReturnRate/100), years)
	furtureRealValue := futureValue / math.Pow((1+inflationRate/100), years)

	// formattedRV := fmt.Sprintf("Future Value: %.2f\n", futureValue)
	// formattedRealRV := fmt.Sprintf("Future Real Value: %.2f\n", furtureRealValue)
	// fmt.Print(formattedRV)
	// fmt.Print(formattedRealRV)
	// fmt.Printf("Future Value: %.2f\nFuture Real Value: %.2f\n", futureValue, furtureRealValue)
	fmt.Printf(`Future Value: %.2f
	Future Real Value: %.2f`, futureValue, furtureRealValue)

}
