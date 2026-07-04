package main

import "fmt"

func main() {
	fmt.Println(sumup([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}))
	fmt.Println(sumup_v2(1, 2, 3, 4, 5, 6, 7, 8, 9))
}

func sumup(number []int) int {
	sum := 0

	for _, val := range number {
		sum += val
	}

	return sum
}

func sumup_v2(number ...int) int { // variadic funtion
	sum := 0

	for _, val := range number {
		sum += val
	}

	return sum
}
