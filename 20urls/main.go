package main

import (
	"fmt"
	"net/url"
)

const myurl = "https://arnav-singh-portfolio.netlify.app/"

func main() {
	fmt.Println("Welcome to URLS")
	fmt.Println(myurl)

	result, _ := url.Parse(myurl)

	// fmt.Println(result.Scheme)
	// fmt.Println(result.Host)
	// fmt.Println(result.Path)
	// fmt.Println(result.Port())

	qparams := result.Query()
	fmt.Printf("The type of query params is: %T\n", qparams) //these are of key value type

	partsOfUrl := &url.URL{
		Scheme:  "https",
		Host:    "lco.dev",
		Path:    "tutcss",
		RawPath: "user=arnav",
	}
	anotherUrl := partsOfUrl.String()
	fmt.Println(anotherUrl)
}
