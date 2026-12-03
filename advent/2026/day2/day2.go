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

	// start at read, aim for as far away as possible
	cur = 0
	for {
		next := nextFarthest(cur, counts)
		if next == -1 {
			break
		}
		if cur != next {
			s2 += dist(cur, next)
			counts[next]--
		} else {
			s2 += counts[cur] * 6
			counts[cur] = 0
		}
		cur = next
	}

	return s1, s2, nil
}

// dist calculates the wrapped distance between the current and next color
func dist(cur, next int) int {
	if cur >= next {
		return 6 - (cur - next)
	} else {
		return next - cur
	}
}

// next farthest finds the next farthest color that still has counts left
func nextFarthest(cur int, counts [6]int) int {
	for i := 6; i >= 0; i-- {
		next := (cur + i) % 6
		if counts[next] > 0 {
			return next
		}
	}
	return -1
}
