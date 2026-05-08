package main

import "fmt"

const name string = "Sam"

func main() {

	const (
		port = 5000
		url  = "http://localhost"
	)
	fmt.Println(name)
	fmt.Println(port, url)
}
