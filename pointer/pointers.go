package main

import "fmt"

// Pointer is created with 2 obj:
// 1. non create copy value -> memory
// 2. Mutation directly.

func main() {
	age := 22

	fmt.Println("Age: ", age)
	adultYears := getAdultYears(&age)
	fmt.Println(adultYears)
	fmt.Println("Age: ", age)
}

func getAdultYears(age *int) int {
	*age -= 18
	return *age
}
