package main

import "fmt"

func main() {
	// Task: Put 15, 25, and 5 points in a map for three teams. Use range to
	// count how many teams scored at least 15 and print the count.
	//
	// Expected output:
	// 2
	//
	// Replace the practice print or extend the starter with your code.
	scores := map[string]int{"Owls": 15, "Bears": 25, "Cats": 5}
	fmt.Println(scores)
}
