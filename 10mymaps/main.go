package main

import "fmt"

func main() {
	fmt.Println("Welcome to maps in Go Lang")

	languages := make(map[string]string)

	languages["JS"] = "Javascript"
	languages["PY"] = "Python"

	languages["RB"] = "Ruby"

	fmt.Println("List of Languages ", languages)
	fmt.Println("JS is short for  ", languages["JS"])

	delete(languages, "RB")
	fmt.Println("List of Languages ", languages)

	//loops are interesting in Go lang

	for key, value := range languages {
		fmt.Printf("For key %v , the value is %v\n", key, value)
	}
}
