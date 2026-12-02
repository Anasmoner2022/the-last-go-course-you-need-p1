package main

import "fmt"

func main() {
	scores := make([]int, 2, 4)
	scores[1] = 10
	fmt.Println(scores, len(scores), cap(scores))
}
