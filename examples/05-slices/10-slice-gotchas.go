package main

import "fmt"

func main() {
	scores := []int{10, 0}
	view := scores[:1]
	view[0] = 30
	fmt.Println(scores)
}
