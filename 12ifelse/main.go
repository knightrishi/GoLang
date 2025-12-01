package main

import "fmt"

func main() {
	fmt.Println("Welcome to if-else of Go Lang")
	var loginCount int
	var result string
	fmt.Print("Please Enter The loginCount: ")
	fmt.Scan(&loginCount)

	if loginCount < 10 {
		result = "regular user"
	} else if loginCount > 10 {
		result = "Watch Out"
	} else {
		result = "LoginCount is Exactly 10"
	}
	fmt.Println(result)

	if 9%2 == 0 {
		fmt.Println("The given value is Even")
	} else {
		fmt.Println("The number is odd")
	}

	//important for web request handleling
	if num := 3; num > 10 {
		fmt.Println("The number is grater than 10")
	} else {
		fmt.Println("The number is smaller than 10")
	}

}
