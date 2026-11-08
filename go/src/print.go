
package main

import "fmt"

func main() {
	type foo struct { a int; b string; }
	var p func(...any) (int, error)
	p = fmt.Println

	f := foo { a: 5, b: "bob" }
	fmt.Printf("with +: %+[1]v\twith #: %#[1]v\tunadorned: %[1]v\n", f)

	p("hello world")
	p("hello", "world")      // Println does insert space

	// Print inserts a space between arguments only if neither is a string
	p = fmt.Print
	p("hello", "world", "\n")  // Print does *not* insert space
	p("hello", 6, 7, "world", "\n")  // Does insert space between 6 and 7


}
