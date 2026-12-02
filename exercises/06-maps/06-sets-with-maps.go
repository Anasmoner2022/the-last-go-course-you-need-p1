package main

import "fmt"

func main() {
	// Task: Create a set with Owls and Bears marked true. Delete Owls and print
	// whether each team is in the set, Owls first.
	//
	// Expected output:
	// false true
	//
	// Replace the practice print or extend the starter with your code.
	answered := map[string]bool{"Owls": true, "Bears": true}
	fmt.Println(answered)
}
