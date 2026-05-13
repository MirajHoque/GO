package main

import (
	"fmt"
	"math"
)

func sayGreeting(n string) {
	fmt.Printf("Good Morning %v \n", n)
}

func sayBye(n string) {
	fmt.Printf("Goodbye %v \n", n)
}

// funciton as argumnet
func cycleName(n []string, f func(string)) {
	for _, v := range n {
		f(v)
	}
}

// float64 before {}: return type
func circleArea(r float64) float64 {
	return math.Pi * r * r
}

func main() {
	sayGreeting("mita")
	sayBye("miraj")
	cycleName([]string{"mita", "miraj", "mila"}, sayGreeting)
	cycleName([]string{"mita", "miraj", "mila"}, sayBye)

	a1 := circleArea(10.5)
	a2 := circleArea(15)

	fmt.Println(a1, a2)
	fmt.Printf("circle 1 is %0.3f and circle 2 is %0.3f", a1, a2)
}
