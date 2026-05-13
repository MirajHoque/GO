package main

import (
	"fmt"
)

func main() {
	//arraies of 3 items
	//var ages [3] int = [3]int{20, 25, 30}
	var ages = [3]int{20, 25, 30}
	names := [4]string{"zara", "zabir", "zaifa", "samira"}
	names[1] = "ayan"

	fmt.Println(ages, len(ages))
	fmt.Println(names, len(names))

	//slices (use array under the hood)
	// not fixed length
	var scores = []int{10, 20, 30}
	scores[2] = 50
	//append(scores, 85) //return new slices

	scores = append(scores, 85) //automatically return new slices and new slice assigned to score

	fmt.Println(scores, len(scores))

	//slice ranges
	// way to get a range of elements form an existing array of slice and store them in new slice

	rangeOne := names[1:3]  //postion 1 to 3(inclusive to first number but not second)
	rangeTwo := names[2:]   // position 2 to end
	rangeThree := names[:3] // start to 3

	fmt.Println(rangeOne, rangeTwo, rangeThree)

	rangeOne = append(rangeOne, "someone")
	fmt.Println(rangeOne)

}
