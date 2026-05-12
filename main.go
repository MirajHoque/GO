package main

import "fmt"

func main() {
	//strings
	var first_name string = "Ashraful Hoque"
	//automatically infer the type
	var last_name = "Miraj"
	var alias string

	fmt.Println(first_name, last_name, alias)
	first_name = "zabir"
	alias = "Hoque"

	fmt.Println(first_name, last_name, alias)

	// shorthand of declare variable, can't use outside function
	surname := "Mr"
	fmt.Println(surname)

	// ints
	var ageOne int = 20
	var ageTwo = 30
	ageThree := 40
	fmt.Println(ageOne, ageTwo, ageThree)

	// bits and memory
	var numONe int16 = 215
	var numthree uint8 = 25

	fmt.Println(numONe, numthree)

	//float
	var scoreOne float32 = 25.98
	var scoreTwo float64 = 8888844555565666.54444

	fmt.Println(scoreOne, scoreTwo)
}
