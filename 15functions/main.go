package main

import "fmt"

func main() {
	greeter()
	fmt.Println("Welcome to the fuction in Gop Lang")
	greeterTwo()
	res := sum(18, 18)
	fmt.Println("The Sum is", res)
	res1, msg := proSum(180, 178, 90, 78, 67, 56, 789, 45)
	fmt.Println("The Sum is", res1)
	fmt.Println("The msg is", msg)
}
func greeter() {
	fmt.Println("Namaste ji!!!!!!")

}
func greeterTwo() {
	fmt.Println("Namaste ji from method 2!!!!!!")

}

func sum(a int, b int) int {
	return a + b
}

//here values is a slice
func proSum(values ...int) (int, string) {
	total := 0
	for _, va := range values {
		total += va
	}
	return total, "hi Pro Result is this"
}
