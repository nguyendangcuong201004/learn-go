package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/structs-projects-pratice/note"
)

func main() {
	title := getInput("Title: ")
	content := getInput("Content: ")

	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	userNote.Display()
}

func getInput(prompt string) string {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin)
	value, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}
	value = strings.TrimSuffix(value, "\n")
	value = strings.TrimSuffix(value, "\r")

	return value
}
