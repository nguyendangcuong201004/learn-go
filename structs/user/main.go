package user

import "fmt"

type str string

func (text str) log() {
	fmt.Println(text)
}

func main() {
	var name str = "Nguyen Dang Cuong"
	name.log()
}
