package main

import "fmt"

func main() {
	// Task: Create a four-element array of ints with values 1–4. Slice it from
	// index 2 up to index 3. Print the slice, its length, and its capacity.
	//
	// Expected output:
	// [3] 1 2
	//
	// Replace the practice print or extend the starter with your code.
	data := [4]int{1, 2, 3, 4}
	fmt.Println(data)
}
