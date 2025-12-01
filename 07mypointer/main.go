package main

import "fmt"

func main() {
	var myNumber int = 23

	var ptr = &myNumber

	fmt.Println("The actual address is ", ptr)
	fmt.Println("The actual value is ", *ptr+2)
}
// * ka matlab samajh lo — value at that address whether that’s an int, a char, a struct, or something else