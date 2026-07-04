package conversion

import (
	"errors"
	"strconv"
)

func StringtoFloat(lines []string) ([]float64, error) {
	prices := make([]float64, len(lines))
	for i, val := range lines {
		floatPrice, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return nil, errors.New("Failed to convert string to float!")
		}
		prices[i] = floatPrice
	}
	return prices, nil
}
