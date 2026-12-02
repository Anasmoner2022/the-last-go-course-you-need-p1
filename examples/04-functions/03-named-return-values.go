package main

import "fmt"

func startingPosition() (points int, round int) {
	round = 1
	return points, round
}

func main() {
	points, round := startingPosition()
	fmt.Println(points, round)
}
