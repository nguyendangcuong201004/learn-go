package main

import "fmt"

type Product struct {
	title string
	id    string
	price float32
}

// func main() {
// 	// var productNames [4]string = [4]string{"A", "B", "C", "D"}

// 	prices := [4]float64{1, 2, 3, 4}
// 	a := prices[1:3] // 2 3
// 	b := a[1:3]      // 3 ..
// 	// fmt.Println(prices)
// 	// fmt.Println(productNames)

// 	// featurePrices := prices[:3] // index i: 1 -> 3 - 1 = 2 // i = 1; i = 2
// 	// featurePrices := prices[1:]
// 	// highlightedPrices := featurePrices[:1]
// 	// highlightedPrices[0] = 999
// 	// fmt.Println(highlightedPrices)
// 	fmt.Println(len(a), cap(a)) // 1 3
// 	fmt.Println(len(b), cap(b)) // 1 3
// }

func main() {
	prices := []float64{10.99, 8.99}
	fmt.Println(prices[0:1])
	prices[1] = 9.99
	prices = append(prices, 5.99)
	fmt.Println(prices[1:])

}
