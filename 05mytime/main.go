package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Welcome to the study of time in Golang")

	pt := time.Now()

	// fmt.Println("The current time now is", pt)

	fmt.Println("The Date is formatted in", pt.Format("01-02-2006")) //must have to use this specific date
	fmt.Println("The time is formatted in", pt.Format("15:04:05"))   // must have to use this specifiic time to format
	fmt.Println("The Day is formatted in", pt.Format("Monday"))      //must have to the specufiic Day

	cD := time.Date(2025, time.May, 27, 20, 20, 20, 20, time.UTC)

	fmt.Println("The Created time is", cD)
	fmt.Println("The Date is formatted in", cD.Format("02-01-2006 15:04:05 Monday"))
}
