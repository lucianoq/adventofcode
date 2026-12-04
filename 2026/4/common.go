package main

import (
	"bufio"
	"os"
)

func parseInput() []string {
	var list []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		list = append(list, scanner.Text())
	}
	return list
}

func findShortest(s string) int {
	for period := 1; period < len(s); period++ {
		if fits(s, period) {
			return period
		}
	}
	return len(s)
}

func fits(s string, period int) bool {
	slot := make([]byte, period)

	for i := range len(s) {
		c, j := s[i], i%period

		switch {

		// '?' is a non-constraint
		case c == '?':

		// assign constraint
		case slot[j] == 0:
			slot[j] = c

		// check constraint
		case slot[j] != c:
			return false
		}
	}
	return true
}
