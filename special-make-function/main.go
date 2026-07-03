package main

import "fmt"

type floatMap map[string]float64

func (m floatMap) output() {
	fmt.Println(m)
}

func main() {
	userNames := make([]string, 2, 5)

	userNames[0] = "Phuong"

	userNames = append(userNames, "Cuong")
	userNames = append(userNames, "Son")

	fmt.Println(userNames)

	courses := make(floatMap, 10)
	courses["go"] = 4.7
	courses["react"] = 4.8

	fmt.Println(courses)
	courses.output()

	// for loops with arrays, slices, maps
	for i, v := range userNames {
		fmt.Println("Index:", i, "Value:", v)
	}

	for i, v := range courses {
		fmt.Println("Key:", i, "Value:", v)
	}

}
