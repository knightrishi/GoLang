package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	fmt.Println("Welcome to Web req. Verb")
	PerformGetRequest()
	PerformPostFormRequest()
}

func PerformGetRequest() {
	const myUrl = "http://localhost:8000/get"

	response, err := http.Get(myUrl)

	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	fmt.Println("Ststus Code:", response.StatusCode)
	fmt.Println("Content elngth is:", response.ContentLength)

	content, _ := io.ReadAll(response.Body)
	fmt.Println(string(content)) //as content is in byte format

}
func PerformPostRequest() {
	const myurl = "http://localhost:8000/post"

	//fake json payload
	requestBody := strings.NewReader(`
	{
			"Coursename":"Go Lang",
			"Price":299,
			"Platform":"learncodeOnline"
	}
	`)

	respone, err := http.Post(myurl, "application/json", requestBody)

	if err != nil {
		panic(err)
	}
	defer respone.Body.Close()
	content, _ := io.ReadAll(respone.Body)
	fmt.Println(string(content))
}

func PerformPostFormRequest() {
	const myurl = "http://localhost:8000/postform"

	//fake json payload

	data := url.Values{}
	data.Add("firstname", "Arnav")
	data.Add("lastname", "Singh")

	res, err := http.PostForm(myurl, data)

	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	content, _ := io.ReadAll(res.Body)
	fmt.Println(string(content))
}
