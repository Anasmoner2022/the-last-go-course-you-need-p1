package main

import "fmt"

func main() {
	scores := map[string]int{"Owls": 10}
	sameName := "Ow" + "ls"
	fmt.Println(scores[sameName])
}
