package main

import "fmt"

func main() {
	scores := []int{10, 0}
	scores = append(scores, 20)
	snapshot := make([]int, len(scores))
	n := copy(snapshot, scores)
	fmt.Println(snapshot, n)
}
