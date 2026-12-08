package main

import "fmt"

func main() {
	g := parseInput()
	g.assignCoords()

	for _, orient := range orientations {
		// rotate or reflect
		grid := g.grid.apply(orient)

		p1 := grid.find("1")
		offset := P{47 - p1.r, 30 - p1.c}
		translate := func(p P) P {
			return P{p.r + offset.r, p.c + offset.c}
		}

		// anchor to 1's coordinates
		grid = grid.apply(translate)

		if grid[P{29, 59}] == "2" &&
			grid[P{56, 35}] == "3" {

			p := grid.find("2026")
			fmt.Printf("%d,%d\n", p.r, p.c)
			return
		}
	}
	panic("no orientation matches")
}

// The 8 symmetries of a square: 4 rotations, then 4 reflections.
var orientations = []func(P) P{
	func(p P) P { return P{p.r, p.c} },
	func(p P) P { return P{p.c, -p.r} },
	func(p P) P { return P{-p.r, -p.c} },
	func(p P) P { return P{-p.c, p.r} },
	func(p P) P { return P{p.c, p.r} },
	func(p P) P { return P{-p.c, -p.r} },
	func(p P) P { return P{p.r, -p.c} },
	func(p P) P { return P{-p.r, p.c} },
}

func (g Grid) apply(fn func(P) P) Grid {
	newGrid := make(Grid, len(g))
	for p, val := range g {
		newGrid[fn(p)] = val
	}
	return newGrid
}

func (g Grid) find(node string) P {
	for p, val := range g {
		if val == node {
			return p
		}
	}
	panic("node not found")
}
