package main

import (
	"fmt"
	"strings"
)

func main() {
	program := parseInput()

	travelled := len(program) * n
	for i := 1; i < n; i++ {
		if strings.IndexByte(program, line[i]) >= 0 {
			travelled -= n - i
			break
		}
	}

	fmt.Println(travelled)
}
