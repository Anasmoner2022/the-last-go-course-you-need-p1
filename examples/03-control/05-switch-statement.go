package main

import "fmt"

func main() {
	choice := "D"
	switch choice {
	case "A", "B", "C", "D":
		fmt.Println("Answer accepted")
	default:
		fmt.Println("Choose A to D")
	}
}
