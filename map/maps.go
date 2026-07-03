package main

import (
	"fmt"
)

func main() {
	websites := map[string]string{
		"Google":              "https://google.com",
		"Amazon Web Services": "http://aws.com",
	}

	fmt.Println(websites)
	fmt.Println(websites["Amazon Web Services"])
	websites["Linkedin"] = "http://linkedin.com"

	delete(websites, "Google")
	fmt.Println(websites)

	fmt.Println("______________________")

	for index, value := range websites {
		fmt.Println("Index: ", index)
		fmt.Println("Value: ", value)
	}
}
