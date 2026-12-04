package main

import "fmt"

func main() {
	fqs := freqs()

	type entry struct{ fq, id int }
	var top [3]entry

	for id, fq := range fqs {

		switch {
		case fq > top[0].fq:
			top[2] = top[1]
			top[1] = top[0]
			top[0] = entry{fq, id}

		case fq > top[1].fq:
			top[2] = top[1]
			top[1] = entry{fq, id}

		case fq > top[2].fq:
			top[2] = entry{fq, id}
		}

	}

	fmt.Println(top[0].id * top[1].id * top[2].id)
}
