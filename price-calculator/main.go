package main

import (
	"fmt"

	"example.com/price-calculator/filemanager"
	"example.com/price-calculator/prices"
)

func main() {
	TaxRates := []float64{0, 0.07, 0.1, 0.15}
	for _, val := range TaxRates {
		fm := filemanager.New("pricesssss.txt", fmt.Sprintf("result_%.0f.json", val*100))
		// cmdm := cmdmanager.New()
		jobPrices := prices.NewTaxIncludedPriceJob(fm, val)
		// jobPrices := prices.NewTaxIncludedPriceJob(cmdm, val)
		err := jobPrices.Process()
		if err != nil {
			fmt.Println("Couldn't process job")
			fmt.Println(err)
			return
		}

	}
}
