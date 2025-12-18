package main

import "fmt"

// Different ways to declare variables in Go

func vars() {
	// Method 1: Declare variable with var keyword and specify type
	var a int = 10
	// Method 2: Declare variable with var keyword without type (type inferred)
	var b = 60
	// Method 3: Declare multiple variables in a single line
	var c, d int = 20, 30
	// Method 4: Declare variable without initialization
	var e int
	e = 50
	// Method 5: Type inference | shorthand initialization
	f := 40

	fmt.Printf("a: %d b: %d c: %d d: %d e: %d f: %d\n", a, b, c, d, e, f)
}
