package main

import "fmt"

func grade() (int, bool) {
	return 10, true
}

func main() {
	points, _ := grade()
	fmt.Println(points)
}
