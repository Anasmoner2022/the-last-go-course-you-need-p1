package main

import "fmt"

func main() {
	var pending []int
	finished := []int{}
	fmt.Println(pending == nil, finished == nil)
	fmt.Println(len(pending), len(finished))
}
