/*
package declartion: this program builds into a excutable go program
Every go file will be part of a package(collection of files and code)
main: tells go compiler code should be compiled into a executable program at the end

	      go will create standalone executable file if we chose to build the app and running the file
				will start our program
*/
package main

// formating string and printing messages
import "fmt"

/*
entry point of the app, go will automatically fired when run the program.

	there must be only one main function in the app
*/
func main() {
	fmt.Println("Hello, world")
}
