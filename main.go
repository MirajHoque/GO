package main

import (
	"fmt"
)

func main() {
	x := 0
	// while loop but in go use for keyword
	// for keyword for for loop, while loop

	//while in go| while x is less than 5
	for x < 5 {
		fmt.Println("value of x is:", x)
		x++
	}

	// for loop
	for i := 0; i < 5; i++ {
		fmt.Println("value of i is:", i)
	}

	// cycle through slice
	names := []string{"mita", "miraj", "mila"}

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	for index, value := range names {
		fmt.Printf("the value at index %v is %v \n", index, value)
	}

	//cycle thorugh value
	for _, value := range names {
		fmt.Printf("the value is %v \n", value)
	}

}
