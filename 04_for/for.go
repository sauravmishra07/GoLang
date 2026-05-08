package main

import "fmt"

func main() {

	//  while loop
	i := 1
	for i <= 7 {
		fmt.Println(i)
		i++
	}

	// Classic for loop
	for j := 0; j <= 10; j++ {
		fmt.Println(j + 20)
	}

	//  using range 
	for k := range 10 {
		fmt.Println( k)
	}
}
