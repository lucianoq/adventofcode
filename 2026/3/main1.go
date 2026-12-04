package main

import "fmt"

func main() {
	trees, maxR, maxC := parseInput()

	squares := 0
	for t := range trees {
		for s := 1; t.r+s < maxR && t.c+s < maxC; s++ {
			t2 := P{t.r + s, t.c}
			t3 := P{t.r, t.c + s}
			t4 := P{t.r + s, t.c + s}
			if trees[t2] && trees[t3] && trees[t4] {
				squares++
			}
		}
	}

	fmt.Println(squares)
}
