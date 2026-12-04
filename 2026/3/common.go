package main

import (
	"bufio"
	"os"
)

type P struct{ r, c int }

func parseInput() (map[P]bool, int, int) {
	trees := map[P]bool{}
	var rows, cols int

	scanner := bufio.NewScanner(os.Stdin)
	for ; scanner.Scan(); rows++ {
		line := scanner.Text()
		cols = max(cols, len(line))
		for c, ch := range line {
			if ch == '#' {
				trees[P{rows, c}] = true
			}
		}
	}
	return trees, rows, cols
}
