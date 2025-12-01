package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Variables in GO Language")
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Give Rating")

	// comma ok || err ok syntx as Go does not have try catch it trat every thing as eithrt true or false value

	input, _ := reader.ReadString('\n')
	fmt.Println("Thanks for rating ", input)
}
