package main

import "fmt"

func main() {
	stamp := func(round string) string {
		return "[" + round + "]"
	}
	fmt.Println(stamp("Warm-up"))
}
