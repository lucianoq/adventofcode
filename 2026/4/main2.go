package main

import (
	"fmt"
	"strings"
)

func main() {
	ls := parseInput()

	fmt.Println(findShortest(strings.Join(ls, "")))
}
