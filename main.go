package main

import (
	"fmt"
	"math"
)

// Interface: Group together types based on their function they have associated

/* allow us to do things like create some kind of general funciton that can be used
   on multiple types and also group data together
*/

type shape interface {
	area() float64
	circumf() float64
}
type square struct {
	length float64
}

type circle struct {
	radius float64
}

// square methods
func (s square) area() float64 {
	return s.length * s.length
}

func (s square) circumf() float64 {
	return s.length * 4
}

// circle method
func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c circle) circumf() float64 {
	return 2 * math.Pi * c.radius
}

func printShapeInfo(s shape) {
	fmt.Printf("ara of %T is: %0.2f \n", s, s.area())
	fmt.Printf("circumference of %T is: %0.2f", s, s.circumf())
}

func main() {
	shapes := []shape{
		square{length: 15.2},
		circle{radius: 7.5},
		circle{radius: 12.3},
		square{length: 4.9},
	}

	for _, value := range shapes {
		printShapeInfo(value)
		fmt.Println("---")
	}

}
