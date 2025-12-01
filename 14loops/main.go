package main

import "fmt"

func main() {
	fmt.Println("Welcome to Loops in go lang")

	days := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thrusday", "Saturaday"}

	fmt.Println(days)

	// for i := 0; i < len(days); i++ {
	// 	fmt.Println(days[i])
	// }

	// for i := range days {
	// 	fmt.Println(days[i])
	// }

	// for index, day := range days {
	// 	fmt.Printf("The index is %v and the day is %v\n", index, day)
	// }

	rog := 1
	for rog < 10 {
		if rog == 9 {
			goto loc

		}
		if rog == 5 {
			rog++
			continue
		}
		fmt.Println("The value is", rog)
		rog++
	}
loc:
	fmt.Println("Hello kya Haal This is the end of the loop")
}
