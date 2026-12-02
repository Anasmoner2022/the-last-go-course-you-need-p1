package main

import "fmt"

func main() {
	score := 20
	answered := true
	qualified := score >= 20 && answered
	fmt.Println(qualified)
}
