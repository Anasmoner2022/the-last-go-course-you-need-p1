package main

import (
	"fmt"
	"maps"
)

func main() {
	scores := map[string]int{"Owls": 10}
	snapshot := maps.Clone(scores)
	snapshot["Owls"] = 30
	fmt.Println(scores["Owls"], snapshot["Owls"])
}
