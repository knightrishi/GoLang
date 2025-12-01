package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Welcome to The Slice Module")

	var fruitList = []string{"Pineapple", "Banana", "Dragonfruit"}

	fmt.Printf("The type of the fruitList is %T\n", fruitList)

	fruitList = append(fruitList, "Apple", "Papaya")
	fmt.Println(fruitList)

	fruitList = append(fruitList[1:3])
	fmt.Println(fruitList)

	highScores := make([]int, 4)
	highScores[0] = 255
	highScores[1] = 355
	highScores[2] = 155
	highScores[3] = 55
	//highScores[4] = 855//panic: runtime error: index out of range [4] with length 4

	highScores = append(highScores, 1775, 875, 975)
	fmt.Println(highScores)

	sort.Ints(highScores)
	fmt.Println(highScores)
	fmt.Println(sort.IntsAreSorted(highScores))

	//how to remove valuses from slice based on indexes

	var cousrs = []string{"react", "js", "swift", "python", "ruby"}
	fmt.Println(cousrs)
	var index int = 2
	cousrs = append(cousrs[:index], cousrs[index+1:]...) //swift will be removed
	fmt.Println(cousrs)
}
