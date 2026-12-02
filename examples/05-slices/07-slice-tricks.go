package main

import "fmt"

func main() {
	rounds := []string{"Warm-up", "Practice", "Final"}
	rounds = append(rounds[:1], rounds[2:]...)
	fmt.Println(rounds)
}
