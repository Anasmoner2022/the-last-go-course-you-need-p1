package main

import "fmt"

func main() {
	defer fmt.Println("Close room")
	defer fmt.Println("Show scores")
	fmt.Println("Last answer")
}
