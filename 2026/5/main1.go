package main

import (
	"fmt"
	"strconv"
)

func main() {
	possible := map[string]struct{}{}

	keyFns := keys()
	noop := func(s string) string { return s }
	keyFns = append(keyFns, noop)

	for _, k1 := range keyFns {
		s1 := k1("0")
		for _, k2 := range keyFns {
			s2 := k2(s1)
			for _, k3 := range keyFns {
				possible[k3(s2)] = struct{}{}
			}
		}
	}

	total := 0
	for s := range possible {
		num, _ := strconv.Atoi(s)
		total += num
	}

	fmt.Println(total)
}
