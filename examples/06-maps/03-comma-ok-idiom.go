package main

import "fmt"

func main() {
	scores := map[string]int{"Owls": 0}
	score, ok := scores["Owls"]
	fmt.Println(score, ok)
	score, ok = scores["Foxes"]
	fmt.Println(score, ok)
}
