package main

import "fmt"

func main() {
	ls := parseInput()

	total := 0
	for _, w := range ls {
		total += findShortest(w)
	}

	fmt.Println(total)
}
