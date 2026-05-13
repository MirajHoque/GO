package main

import (
	"fmt"
	"strings"
)

// extra set of parenthesis to return mutiple value
func getInitials(n string) (string, string) {
	s := strings.ToUpper(n)
	names := strings.Split(s, " ")

	var initials []string
	for _, value := range names {
		initials = append(initials, value[:1])
	}
	if len(initials) > 1 {
		return initials[0], initials[1]
	}

	return initials[0], "_"
}

func main() {
	// return two values, so use two variables
	firstName, lastName := getInitials("ashraful hoque")
	fmt.Println(firstName, lastName)

	firstName1, lastName1 := getInitials("miraj")
	fmt.Println(firstName1, lastName1)
}
