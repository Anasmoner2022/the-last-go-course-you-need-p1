package main

import "fmt"

func main() {
	bank := [4]string{"A", "B", "C", "D"}
	view := bank[1:3]
	fmt.Println(view, len(view), cap(view))
}
