package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Welce To file handling in Go")
	content := "HEllo Welcome to File Handling"

	file, err := os.Create("./filehandling.txt")

	if err != nil {
		panic(err)
	}

	length, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	}
	fmt.Println("length is:", length)
	defer file.Close()
}
