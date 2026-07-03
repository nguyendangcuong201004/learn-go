package main

import "fmt"

type TransformFn func(int) int

func main() {
	numbers := []int{1, 2, 3, 4}
	doubled := transformNumbers(&numbers, double)
	tripled := transformNumbers(&numbers, triple)
	fmt.Println(doubled)
	fmt.Println(tripled)
}

func transformNumbers(numbers *[]int, transform TransformFn) []int {
	doubleNumbers := []int{}

	for _, v := range *numbers {
		doubleNumbers = append(doubleNumbers, getTransformerFunction(numbers)(v))
	}
	return doubleNumbers
}

func getTransformerFunction(numbers *[]int) TransformFn {
	if (*numbers)[0] == 1 {
		return double
	} else {
		return triple
	}
}

func double(number int) int {
	return number * 2
}

func triple(number int) int {
	return number * 3
}
