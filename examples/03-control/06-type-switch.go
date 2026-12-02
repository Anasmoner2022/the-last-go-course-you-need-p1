package main

import "fmt"

func main() {
	var input any = 10
	switch value := input.(type) {
	case int:
		fmt.Println(value, "points")
	case string:
		fmt.Println("Team:", value)
	default:
		fmt.Println("Unknown input")
	}
}
