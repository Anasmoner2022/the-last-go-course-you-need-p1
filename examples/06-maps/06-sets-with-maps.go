package main

import "fmt"

func main() {
	answered := map[string]bool{}
	answered["Owls"] = true
	fmt.Println(answered["Owls"], answered["Bears"])
}
