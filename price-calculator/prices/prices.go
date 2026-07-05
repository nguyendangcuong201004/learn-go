package prices

import (
	"fmt"

	"example.com/price-calculator/conversion"
	"example.com/price-calculator/iomanager"
)

type TaxIncludedPriceJob struct {
	IOManager         iomanager.IOManager `json:"-"`
	TaxtRate          float64             `json:"tax_rate"`
	InputPrices       []float64           `json:"input_prices"`
	TaxIncludedPrices map[string]string   `json:"tax_inclued_prices"`
}

func (job *TaxIncludedPriceJob) LoadData() error {
	lines, err := job.IOManager.ReadLines()

	if err != nil {
		return err
	}

	prices, err := conversion.StringtoFloat(lines)
	if err != nil {
		return err
	}

	job.InputPrices = prices
	return nil
}

func NewTaxIncludedPriceJob(iom iomanager.IOManager, taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		InputPrices: []float64{10, 20, 30},
		TaxtRate:    taxRate,
		IOManager:   iom,
	}
}

func (job TaxIncludedPriceJob) Process(doneChan chan bool, errorChan chan error) { // method

	err := job.LoadData()

	// errorChan <- errors.New("An Error!")

	if err != nil {
		// return err
		errorChan <- err
		return
	}

	result := make(map[string]string)
	for _, val := range job.InputPrices {
		taxPrice := val + val*job.TaxtRate
		result[fmt.Sprintf("%.2f", val)] = fmt.Sprintf("%.2f", taxPrice)
	}

	job.TaxIncludedPrices = result
	job.IOManager.WriteResult(job)
	doneChan <- true
}
