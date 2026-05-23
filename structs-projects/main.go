package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/structs-projects/note"
	"example.com/structs-projects/todo"
)

type saver interface {
	Save() error
}

// type displayer interface {
// 	Display()
// }

// type outputtable interface {
// 	Save() error
// 	Display()
// }

type outputtable interface {
	saver
	Display()
}

func main() {
	title, content := getNoteData()
	contentTodo := getTodoData()

	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	todo, err := todo.New(contentTodo)

	if err != nil {
		fmt.Println(err)
		return
	}

	err = outputData(userNote)
	if err != nil {
		return
	}

	err = outputData(todo)
	if err != nil {
		return
	}
}

func add[T int | float64 | string](a, b T) T {
	return a + b
}

func printSomething(value interface{}) {
	switch value.(type) {
	case int:
		fmt.Println("Interger: ", value)
	case string:
		fmt.Println("String: ", value)
	}
}

func outputData(data outputtable) error {
	data.Display()
	return saveData(data)
}

func saveData(data saver) error {
	err := data.Save()

	if err != nil {
		fmt.Println("Saving the note failed")
		return err
	}
	fmt.Println("Saving the note succeeded!")
	return nil
}

func getTodoData() string {
	content := getInput("Content todo: ")
	return content
}

func getNoteData() (string, string) {
	title := getInput("Title: ")
	content := getInput("Content: ")

	return title, content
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
