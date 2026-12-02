package main

import "fmt"

func main() {
	// Task: Use maps.Clone to copy map[string]int{"Bears": 5}. Set the clone’s
	// Bears score to 15. Print the original and cloned scores.
	//
	// Expected output:
	// 5 15
	//
	// Replace the practice print or extend the starter with your code.
	scores := map[string]int{"Bears": 5}
	fmt.Println(scores)
}
