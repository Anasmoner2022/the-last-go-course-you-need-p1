package main

import "fmt"

func grade(choice string) (int, bool) {
	if choice == "C" {
		return 10, true
	}
	return 0, false
}

func main() {
	points, correct := grade("C")
	fmt.Println(points, correct)
}
