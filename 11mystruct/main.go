package main

import "fmt"

func main() {
	fmt.Println("Welcome to Struct in Go lang")
	//np inheritance in Go && no super or parent no child concept

	arnav := User{"Arnav Singh", "arnavsng12@gmail.com", true, 20}
	fmt.Println(arnav)
	fmt.Printf("The Users name is %v and his email is %v", arnav.name, arnav.Email) //arnav.name works perfectly because you are still in the same package.
}

type User struct {
	name   string
	Email  string //exported
	Status bool   //exported
	Age    int    //exported
}

//🌟 1. Capital letter = Exported (Public)

// If a struct field or function starts with a capital letter, it becomes exported, meaning it can be accessed outside the package.

// 2. lowercase letter = unexported (Private)

// If a struct field starts with lowercase, it's private to that package.

// type User struct {
//     name string   // private
//     email string  // private
// }
