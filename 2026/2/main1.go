package main

import (
	"fmt"
	"strings"
)

func main() {
	program := parseInput()

	pos, travelled := 0, 0
	for i := 0; i < len(program); i++ {
		t := strings.IndexByte(line, program[i])
		travelled += (t-pos+n-1)%n + 1
		pos = t
	}

	fmt.Println(travelled)
}
