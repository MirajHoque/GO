package main

import (
	"fmt"
)

func main() {
	// made up key and valu pairs
	// key string and value float64
	menu := map[string]float64{
		"soup":    4.99,
		"pie":     7.99,
		"sald":    6.99,
		"pudding": 3.55,
	}

	fmt.Println(menu)
	fmt.Println(menu["pie"])

	// looping maps
	for key, value := range menu {
		fmt.Println(key, "-", value)
	}

	//ints as a key
	phonebook := map[int]string{
		123: "mita",
		456: "miraj",
		789: "mila",
	}

	fmt.Println(phonebook)
	fmt.Println(phonebook[123])

	phonebook[456] = "samira"
	fmt.Println(phonebook)

}
