package main

import "fmt"

func main() {
	for position := range 3 {
		fmt.Println("Question", position+1)
	}
}
