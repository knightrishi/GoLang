package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "https://arnav-singh-portfolio.netlify.app/"

func main() {
	fmt.Println("Welcome to web Reqyests in Go Lang")
	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}
	fmt.Printf("Respone is of type: %T\n", response)
	defer response.Body.Close() //callers responsiblity to close the connection

	databytes, err := io.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}
	content := string(databytes)
	fmt.Println(content)
}
