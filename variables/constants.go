package main

import (
	"fmt"
)

func const_var() {
	// constant variable declaration
	const str = `Constant variables in Go, where a compile time value is assigned to a variable and 
	cannot be changed during the execution of the program.`
	fmt.Println(str)

	const PI float64 = 3.14
	fmt.Println("Value of PI:", PI)

	// PI = 3.14159
	// fmt.Println("New Value of PI:", PI)
	// This will cause a compile-time error

}
