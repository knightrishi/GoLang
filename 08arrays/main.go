package main

import "fmt"

func main() {
	fmt.Println("Wlcome to arrays in GOlang")

	var fruitList [4]string

	fruitList[0] = "Carrot"
	fruitList[1] = "Banana"
	fruitList[2] = "Coconut"
	fruitList[3] = "Pineapple"
	fmt.Println("the fruitList are", fruitList)
	fmt.Println("the size of fruitList are", len(fruitList))

	var vegiiList = [3]string{"Potato", "Brinjal", "Bellpepper"}
	fmt.Println("The vegii list is", vegiiList)
	println("The length of veggi list is", len(vegiiList))
}
