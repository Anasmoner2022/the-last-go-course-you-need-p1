package main

import (
	"fmt"
	"slices"
)

func main() {
	scores := []int{20, 0, 10}
	slices.Sort(scores)
	fmt.Println(scores, slices.Contains(scores, 10))
}
