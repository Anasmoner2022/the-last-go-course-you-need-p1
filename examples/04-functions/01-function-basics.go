package main

import "fmt"

func teamLabel(team string) string {
	return "Team: " + team
}

func main() {
	fmt.Println(teamLabel("Night Owls"))
}
