package main

import "fmt"

func main() {
	const (
		lobby = iota
		question
		reveal
	)
	fmt.Println(lobby, question, reveal)
}
