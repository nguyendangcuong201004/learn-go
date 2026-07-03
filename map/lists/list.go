package list

import "fmt"

func main() {
	prices := []int{1, 2, 3, 4}
	fmt.Println(prices)

	prices = append(prices, 5, 6, 7, 8, 9)
	fmt.Println(prices)

	prices_extend := []int{10, 11, 12, 13, 14, 15}
	prices = append(prices, prices_extend...)
	fmt.Println(prices)
}
