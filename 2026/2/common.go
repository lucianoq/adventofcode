package main

import (
	"bufio"
	"os"
)

const line = "roygbv"

var n = len(line)

func parseInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		return scanner.Text()
	}
	return ""
}
