package main

import "fmt"

func main() {
	fmt.Println("Welcome to Struct in Go lang")

	arnav := User{"Arnav Singh", "arnavsng12@gmail.com", true, 20}
	fmt.Println(arnav)
	fmt.Printf("The Users name is %v and his email is %v\n", arnav.Name, arnav.Email)
	arnav.GetStatus()
	arnav.NewEmail()
	fmt.Printf("The Users name is %v and his email is %v\n", arnav.Name, arnav.Email)

}

type User struct {
	Name   string
	Email  string //exported
	Status bool   //exported
	Age    int    //exported

}

func (u User) GetStatus() {
	fmt.Println("Is user Active", u.Status)

}

//whenever we  passes  struct it passeson a copy so thats wjhy arnav ka emmail abhi bhi arnavsng12@gmail.com ye hai
func (u User) NewEmail() {
	u.Email = "test@go.dev"
	fmt.Println("New Email of the User is", u.Email)

}
