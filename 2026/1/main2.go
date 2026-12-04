package main

import (
	"fmt"
	"math"
)

func main() {
	fqs := freqs()

	type entry struct{ fq, id int }
	var bot = [3]entry{{fq: math.MaxInt}, {fq: math.MaxInt}, {fq: math.MaxInt}}

	for id, fq := range fqs {

		switch {
		case fq < bot[0].fq:
			bot[2] = bot[1]
			bot[1] = bot[0]
			bot[0] = entry{fq, id}

		case fq < bot[1].fq:
			bot[2] = bot[1]
			bot[1] = entry{fq, id}

		case fq < bot[2].fq:
			bot[2] = entry{fq, id}
		}

	}

	fmt.Println(bot[0].id * bot[1].id * bot[2].id)
}
