package main

import "fmt"

type Product struct {
	title string
	id    string
	price float64
}

func main() {
	// 1)
	// hobbies := [3]string{"Games", "Movies", "Music"}
	// fmt.Println(hobbies)

	// 2)
	// hobbies := [3]string{"Games", "Movies", "Music"}
	// fmt.Println(hobbies[0])
	// sliceofHobbies := hobbies[1:]
	// fmt.Println(sliceofHobbies)

	// 3)
	// hobbies := [3]string{"Games", "Movies", "Music"}
	// slice1 := hobbies[:2]
	// slice2 := hobbies[0:2]
	// fmt.Println(slice1)
	// fmt.Println(slice2)

	// 4)
	// hobbies := [3]string{"Games", "Movies", "Music"}
	// slice1 := hobbies[:2]
	// fmt.Println(slice1)
	// slice2 := slice1[1:]
	// fmt.Println(slice2)
	// fmt.Println(cap(slice2))
	// fmt.Printf("before: %p len=%d cap=%d\n", &slice2[0], len(slice2), cap(slice2))

	// slice2 = append(slice2, hobbies[2])

	// fmt.Printf("after:  %p len=%d cap=%d\n", &slice2[0], len(slice2), cap(slice2))

	// 5)
	// goals := []string{"Devops", "Backend"}
	// fmt.Println(goals)

	// 6)
	// goals := []string{"Devops", "Backend"}
	// goals[1] = "Golang"
	// goals = append(goals, "Backend")
	// fmt.Println(goals)

	// 7) Ex Struct
	products := []Product{{title: "Macbook pro 12", id: "1", price: 2000}, {title: "Macbook pro 13", id: "2", price: 3000}}
	fmt.Println(products)
	products = append(products, Product{title: "Iphone17", id: "3", price: 2000})
	fmt.Println(products)
}
