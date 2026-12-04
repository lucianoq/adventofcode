package main

import (
	"bufio"
	"os"
	"strconv"
)

func parseInput() []int {
	var list []int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		n, _ := strconv.Atoi(scanner.Text())
		list = append(list, n)
	}

	return list
}

func freqs() map[int]int {
	fqs := map[int]int{}
	for _, n := range parseInput() {
		fqs[n]++
	}
	return fqs
}
