package main

import "fmt"

func main() {
	fmt.Println("Variables in GO Language")
	var user string = "Arnav"
	fmt.Println("user")
	fmt.Printf("the typr of user is %T \n ", user)

	var smallval uint8 = 0
	fmt.Println("smallval")
	fmt.Printf("the typr of user is %T \n ", smallval)

	var smallfloat float32
	fmt.Println(smallfloat)
	fmt.Printf("the typr of user is %T \n ", smallfloat)
	//no var

	numb := 32 //it is used only indised a method not allowed outside any method like globally
	fmt.Println(numb)

}
