package main

import "fmt"

func main() {
	scores := map[string]int{"Owls": 10, "Bears": 20}
	total := 0
	for _, score := range scores {
		total += score
	}
	fmt.Println(total)
}
