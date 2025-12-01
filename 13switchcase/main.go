package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("Welcome to switch case in Go Lang")
	diceNum := rand.Intn(6) + 1

	fmt.Println("Value of dice is ", diceNum)

	switch diceNum {
	case 1:
		fmt.Println("Dice Value is 1 and yoyu can open ")

	case 2:
		fmt.Println("If open, move 2 spot ")

	case 3:
		fmt.Println("If open, move 3 spot ")

	case 4:
		fmt.Println("If open, move 4 spot ")

	case 5:
		fmt.Println("If open, move 5 spot ")

	case 6:
		fmt.Println("If open, move 6 spot and roll again ")
	}
}
