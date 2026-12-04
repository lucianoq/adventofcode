package main

import "fmt"

func main() {
	trees, _, _ := parseInput()

	squares := 0

	for t1 := range trees {
		for t2 := range trees {
			if t1 == t2 {
				continue
			}

			// check they have the same parity
			// or the mid point would be non-integer
			if (t1.r+t1.c)&1 != (t2.r+t2.c)&1 {
				continue
			}

			t3 := P{
				(t1.r + t2.r - t2.c + t1.c) / 2,
				(t1.c + t2.c + t2.r - t1.r) / 2,
			}
			t4 := P{
				(t1.r + t2.r + t2.c - t1.c) / 2,
				(t1.c + t2.c - t2.r + t1.r) / 2,
			}

			if trees[t3] && trees[t4] {
				squares++
			}
		}
	}

	// I found a square for each of the vertices
	fmt.Println(squares / 4)
}
