package main

import "fmt"

func main() {
	g := parseInput()
	g.assignCoords()

	fmt.Println(g.grid[P{g.size / 2, g.size / 2}])
}
