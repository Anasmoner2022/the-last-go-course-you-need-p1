package main

import "fmt"

func main() {
	scores := [][]int{{10, 20}, {30}}
	fmt.Println(scores[0][1], len(scores[1]))
}
