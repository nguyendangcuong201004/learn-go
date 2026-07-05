package main

import (
	"fmt"

	"example.com/price-calculator/filemanager"
	"example.com/price-calculator/prices"
)

func main() {
	TaxRates := []float64{0, 0.07, 0.1, 0.15}
	doneChans := make([]chan bool, len(TaxRates))
	errorChans := make([]chan error, len(TaxRates))

	for index, val := range TaxRates {
		doneChans[index] = make(chan bool)
		errorChans[index] = make(chan error)
		fm := filemanager.New("prices.txt", fmt.Sprintf("result_%.0f.json", val*100))
		// cmdm := cmdmanager.New()
		jobPrices := prices.NewTaxIncludedPriceJob(fm, val)
		// jobPrices := prices.NewTaxIncludedPriceJob(cmdm, val)
		// err := jobPrices.Process()
		go jobPrices.Process(doneChans[index], errorChans[index])
		// if err != nil {
		// 	fmt.Println("Couldn't process job")
		// 	fmt.Println(err)
		// 	return
		// }
	}

	for index, _ := range TaxRates {
		select {
		case err := <-errorChans[index]:
			if err != nil {
				fmt.Println(err)
			}
		case <-doneChans[index]:
			fmt.Println("Done!")
		}
	}
}
