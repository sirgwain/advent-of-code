//go:build !arm64 || purego

package day1

import (
	"bytes"
	"fmt"

	"github.com/sirgwain/advent-of-code/advent"
)

func solve(input []byte) (s1, s2 int) {
	var counts [1024]byte
	input = bytes.TrimSpace(input)
	n := bytes.IndexByte(input, '\n')
	var n1, n2, n3 int
	var cn1, cn2, cn3 byte
	for i := 0; i < len(input); i += n + 1 {
		num := advent.AtoiFixed(input[i : i+n])
		counts[num]++

		// keep track of the 3 most common numbers
		count := counts[num]
		if count > cn1 {
			cn1 = count
			n1, n2, n3 = num, n1, n2
		} else if count > cn2 {
			cn2 = count
			n2, n3 = num, n2
		} else if count > cn3 {
			cn3 = count
			n3 = num
		}
	}

	// part 1, three most common ids multiplied together
	s1 = n1 * n2 * n3
	if advent.Viz.Enabled {
		fmt.Printf("p1 n1: %d, n2: %d, n3: %d\n", n1, n2, n3)
	}

	// part 2, 3 least common ids
	n1, n2, n3 = 0, 0, 0
	cn1, cn2, cn3 = 255, 255, 255
	for num, count := range counts {
		if count == 0 {
			continue
		}
		if count < cn1 {
			cn1 = count
			n1, n2, n3 = num, n1, n2
		} else if count < cn2 {
			cn2 = count
			n2, n3 = num, n2
		} else if count < cn3 {
			cn3 = count
			n3 = num
		}
	}
	s2 = n1 * n2 * n3

	if advent.Viz.Enabled {
		fmt.Printf("p2 n1: %d, n2: %d, n3: %d\n", n1, n2, n3)
	}

	return s1, s2
}
