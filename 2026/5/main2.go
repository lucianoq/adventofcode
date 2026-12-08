package main

import (
	"fmt"
	"strconv"
)

func main() {
	keyFns := keys()

	toDo := []string{"0"}
	visited := map[string]struct{}{}
	total := 0

	for len(toDo) > 0 {
		curr := toDo[0]
		toDo = toDo[1:]

		n, _ := strconv.Atoi(curr)
		total += n

		for _, k := range keyFns {
			next := k(curr)

			if len(next) > 4 {
				continue
			}

			if _, ok := visited[next]; ok {
				continue
			}

			visited[next] = struct{}{}
			toDo = append(toDo, next)
		}
	}

	fmt.Println(total)
}
