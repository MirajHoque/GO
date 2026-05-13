package main

import "fmt"

func main() {
	myBill := newBill("miraj's bills")

	// format function is attched to the bills type
	fmt.Println(myBill.format())

}
