package main

import "fmt"

type Product struct {
	id    string
	title string
	price float64
}

func newProduct(id, title string, price float64) Product {
	return Product{
		id:    id,
		title: title,
		price: price,
	}
}

func main() {
	products := []Product{newProduct("1", "PS4", 500), newProduct("2", "PS5", 600)}
	fmt.Println(products)
	products = append(products, newProduct("3", "Nitendi Switch", 1200))
	fmt.Println(products)
}
