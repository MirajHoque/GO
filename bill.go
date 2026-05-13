package main

import (
	"fmt"
)

// custom data type
type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

// make new bills
func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{"pie": 5.99, "cake": 3.99},
		tip:   0,
	}
	return b
}

// format the bill
// Structs don’t have methods by default, but can attach methods to them
// bill type, variable b
// function is limiting only bill object
func (b bill) format() string {
	fs := "Bill breakdown: \n"
	var total float64 = 0

	//list item
	for k, v := range b.items {
		//This will be 25 charecter long
		// - space to the right
		fs += fmt.Sprintf("%-25v ...$%v \n", k+":", v)
		total += v
	}

	//total
	fs += fmt.Sprintf("%-25v ...$%0.2f", "total:", total)
	return fs
}
