package main

import "fmt"

func main() {
	rounds := []string{"Warm-up", "World", "Wild card"}
	firstTwo := rounds[:2]
	fmt.Println(firstTwo, len(firstTwo))
}
