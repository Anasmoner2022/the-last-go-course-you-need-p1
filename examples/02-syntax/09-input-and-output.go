package main

import "fmt"

func main() {
	var choice string
	fmt.Println("Choose A, B, C, or D")
	fmt.Scan(&choice)
	fmt.Println("You chose", choice)
}
