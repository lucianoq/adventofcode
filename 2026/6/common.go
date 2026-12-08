package main

import (
	"bufio"
	"os"
	"strings"
)

type P struct{ r, c int }

type Grid map[P]string

type Graph struct {
	links map[string]map[string]struct{}
	grid  Grid
	size  int
}

func parseInput() Graph {
	g := Graph{
		links: map[string]map[string]struct{}{},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		from, tos, _ := strings.Cut(line, "-")
		if _, ok := g.links[from]; !ok {
			g.links[from] = map[string]struct{}{}
		}

		for _, to := range strings.Split(tos, ",") {
			if _, ok := g.links[to]; !ok {
				g.links[to] = map[string]struct{}{}
			}

			g.links[from][to] = struct{}{}
			g.links[to][from] = struct{}{}
		}
	}

	return g
}

func (g *Graph) corner() string {
	for from := range g.links {
		if g.isCorner(from) {
			return from
		}
	}
	panic("corner not found")
}

func (g *Graph) isCorner(s string) bool {
	return len(g.links[s]) == 2
}

func (g *Graph) isBorder(s string) bool {
	return len(g.links[s]) < 4
}

func (g *Graph) nextOnBorder(node string, placed map[string]struct{}) string {
	for neighbour := range g.links[node] {
		if _, ok := placed[neighbour]; !ok && g.isBorder(neighbour) {
			return neighbour
		}
	}
	panic("missing neighbour of " + node)
}

func (g *Graph) firstRow(placed map[string]struct{}) []string {
	start := g.corner()
	placed[start] = struct{}{}

	row := []string{start}
	node := start
	for {
		node = g.nextOnBorder(node, placed)
		placed[node] = struct{}{}
		row = append(row, node)

		if g.isCorner(node) {
			break
		}
	}
	return row
}

func (g *Graph) assignCoords() {
	g.grid = Grid{}
	placed := map[string]struct{}{}
	row := g.firstRow(placed)
	g.size = len(row)
	r := 0
	for ; len(row) > 0; r++ {
		var nextRow []string
		for c, node := range row {
			g.grid[P{r, c}] = node

			for neighbour := range g.links[node] {
				if _, ok := placed[neighbour]; ok {
					continue
				}

				placed[neighbour] = struct{}{}
				nextRow = append(nextRow, neighbour)
			}
		}
		row = nextRow
	}
}
