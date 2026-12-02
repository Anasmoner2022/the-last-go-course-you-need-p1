package main

import "fmt"

func main() {
	scores := map[string]int{}
	scores["Owls"] = 0
	scores["Bears"] = 10
	scores["Owls"] = 20
	delete(scores, "Bears")
	fmt.Println(scores["Owls"], len(scores))
}
