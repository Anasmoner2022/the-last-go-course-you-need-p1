package main

import "fmt"

func main() {
Rounds:
	for round := 1; round <= 3; round++ {
		for turn := 1; turn <= 2; turn++ {
			fmt.Println(round, turn)
			if turn == 2 {
				break Rounds
			}
		}
	}
}
