package main

import "fmt"

func main() {
	// Task: Store a score of 20 under Brain Trust. Construct the same key by
	// joining "Brain" and " Trust". Print the lookup’s value and presence flag.
	//
	// Expected output:
	// 20 true
	//
	// Replace the practice print or extend the starter with your code.
	scores := map[string]int{"Brain Trust": 20}
	fmt.Println(scores)
}
