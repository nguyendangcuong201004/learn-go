package main

import "fmt"

func main() {
	fmt.Println(factorial(5))
	fmt.Println(factorial_rev(5))
}

func factorial(number int) int {
	res := 1

	for i := 1; i <= number; i++ {
		res *= i
	}
	return res
}

func factorial_rev(number int) int {
	if number == 1 {
		return 1
	} else {
		return number * factorial_rev(number-1)
	}
}
