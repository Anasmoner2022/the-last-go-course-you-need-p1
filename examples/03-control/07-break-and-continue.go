package main

import "fmt"

func main() {
	for number := 1; number <= 5; number++ {
		if number == 2 {
			continue
		}
		if number == 4 {
			break
		}
		fmt.Println(number)
	}
}
