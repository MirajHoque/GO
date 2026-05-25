package main

import (
	"fmt"
)

/* reuglar funciton without pointer
func updateName(x string) {
	x = "mila"
}
*/

// in this function we are going to accept a pointer to string
/*
	A pointer to string doesn’t hold the string itself,
	but rather the memory address where the string value is stored.
*/
//the function doesn’t get the string itself, it gets the location in memory where the string lives.
func updateName(x *string) {
	//Dereference its using string
	// get the pointer see whats it pointing to and dereference it to get the value in particular block
	*x = "mila"
}

func main() {
	name := "mita"

	//When we pass values into function go copies that value
	// and places this into another block(memory location) where's the funcitons runs.
	//this function would return mita.
	//updateName(name)

	//fmt.Println("memory address of name is:", &name)

	//variable storing the memory locaiton of variable name though m has its own memory location
	m := &name
	fmt.Println("memory address:", m)
	fmt.Println("value at memeory address:", *m)

	fmt.Println(name)
	// pass pointer in the function
	updateName(m)
	fmt.Println(name)

}
