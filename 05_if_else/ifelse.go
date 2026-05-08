package main

import "fmt"

func main() {
	age := 8

	if age >= 18 {
		fmt.Println("He is not virgin anymore")
	} else {
		fmt.Println("He is still virgin")
	}

	newage := 17

	if newage >= 18 {
		fmt.Println("He is not virgin anymore")
	} else if newage == 17 {
		fmt.Println("He is still virgin but will soon be not virgin")
	} else {
		fmt.Println("He is still virgin")
	}

	// We can declare a variable in the if statement and use it in the else if and else statements
	if childage := 14 ; childage >= 18 {
		fmt.Println("The child is adult")
	} else if childage == 18 {
		fmt.Println("The child is just adult")
	} else {
		fmt.Println("The child is not adult ")
	}
}
