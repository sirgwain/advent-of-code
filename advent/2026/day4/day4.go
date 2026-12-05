package day4

import (
	"bytes"
	"fmt"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct{}

var colors = [6]byte{'r', 'o', 'y', 'g', 'b', 'v'}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	for line := range bytes.Lines(bytes.TrimSpace(input)) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		for i := range 8 {
			found := false
			advent.Product(colors[:], i+1, func(seq []byte) bool {
				if checkRepeat(seq, line) {
					if advent.Viz.Enabled {
						fmt.Printf("line: %s, pattern: %s\n", string(line), string(seq))
					}
					found = true
					return false
				}
				return true
			})
			if found {
				s1 += i + 1
				break
			}
		}
	}

	return s1, s2, nil
}

func checkRepeat(pattern []byte, line []byte) bool {

	if advent.Viz.Enabled {
		var out []byte
		for i, pi := 0, 0; i < len(pattern); i, pi = i+1, pi+1 {
			if pattern[pi] == 0 {
				pi = 0
			}
			out = append(out, pattern[pi])
		}
		// fmt.Printf("line: %s, pattern: %s, repeat: %s\n", string(line), string(pattern), string(out))
	}

	for i, pi := 0, 0; i < len(line); i, pi = i+1, pi+1 {
		if pi == len(pattern) {
			// repeat the pattern
			pi = 0
		}
		if pattern[pi] != line[i] && line[i] != '?' {
			return false
		}
	}
	return true
}
