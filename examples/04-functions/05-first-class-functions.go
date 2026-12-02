package main

import "fmt"

func double(score int) int {
	return score * 2
}

func main() {
	rule := double
	fmt.Println(rule(10))
}
