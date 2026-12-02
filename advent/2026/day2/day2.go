package day2

import (
	"bytes"
	"fmt"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct{}

var lookup = [256]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int
	input = bytes.TrimSpace(input)

	// part 1, travel the direction of the input
	// record counts for part 2
	cur := 0
	var counts [6]int
	for _, c := range input {
		next := lookup[c]
		counts[next]++
		d := dist(cur, next)
		s1 += d

		if advent.Viz.Enabled {
			fmt.Printf("c: %s, cur: %d, next: %d, dist: %d, s1: %d\n", string(c), cur, next, d, s1)
		}

		cur = next
	}

	cur = 0
	for range input {
		// find the optimimum next path
		// if we are at y (2) we want another y to travel 6
		// or o (1) to travel 5, or r(0) to travel 4, or v(5) to travel 3, etc
		// for y=2, loop through 2, 1, 0, -1, -2, -3
		for i := cur; i >= cur-6; i-- {
			// check our counts to see if we have a remaining
			// color for this optimal distance
			n := i
			if n < 0 {
				n = 6 + n
			}
			if counts[n] > 0 {
				// we have this color left, use it
				s2 += dist(cur, n)

				if advent.Viz.Enabled {
					fmt.Printf("cur: %d, next: %d, s2: %d\n", cur, n, s2)
				}

				counts[n]--
				cur = n
				break
			}
		}
	}

	return s1, s2, nil
}

func dist(cur, next int) int {
	if cur >= next {
		return 6 - (cur - next)
	} else {
		return next - cur
	}

}
