package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"`
	Price    int
	Platform string   `json:"website"`
	Password string   `json:"-"`              //will completely remove password to whomeever comsumping the api
	Tags     []string `json:"tags,omitempty"` //slices
}

func main() {
	fmt.Println("A bit more json")
	EncodeJson()
}

func EncodeJson() {
	ytCourses := []course{
		{"GO LAng", 299, "Youtube", "abc123", []string{"web-dev", "js"}},
		{"Java Tutorial", 199, "Youtube", "abc123rf", []string{"full-satck", "java"}},
		{"React bootcamp", 399, "Youtube", "mnc123", nil},
	}

	//covert it in json

	finalJson, err := json.MarshalIndent(ytCourses, "*", "\t")

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s\n", finalJson)
}
