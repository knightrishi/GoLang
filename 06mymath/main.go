package main

import (
	"fmt"
	"math/big"

	// "math/rand"
	"crypto/rand"
)

func main() {
	// not needed any more  rand.Seed(30)
	// fmt.Println("The random number is ", rand.Intn(5))

	//random from crypto

	myRand, _ := rand.Int(rand.Reader, big.NewInt(5))
	fmt.Println("My random number", myRand)
}
