package day4

import (
	"bytes"
	"fmt"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct{}

var colors = [6]byte{'r', 'o', 'y', 'g', 'b', 'v'}
var lookup = [256]byte{
	'?': 0,
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	s2input := make([]byte, 0, len(input))

	for line := range bytes.Lines(bytes.TrimSpace(input)) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		pattern := findPattern2(line)
		s1 += len(pattern)

		if advent.Viz.Enabled {
			// check this pattern vs the brute force to make sure we are correct
			check := findPattern(line)
			if len(check) != len(pattern) {
				fmt.Printf("Pattern diff found: line=%s pattern: %s check: %s\n", string(line), string(pattern), string(check))
			}
		}

		s2input = append(s2input, line...)
	}

	pattern := findPattern2(s2input)
	s2 += len(pattern)

	return s1, s2, nil
}

func findPattern(line []byte) []byte {
	var pattern []byte
	for i := range 8 {
		found := false
		advent.Product(colors[:], i+1, func(seq []byte) bool {
			if checkPattern(seq, line) {
				if advent.Viz.Enabled {
					fmt.Printf("line: %s, pattern: %s\n", string(line), string(seq))
				}
				pattern = seq
				found = true
				return false
			}
			return true
		})
		if found {
			break
		}
	}
	return pattern
}

func findPattern2(line []byte) []byte {
	var unique [7]bool
	letterCount := 0
	var letters = make([]int, 0, len(line))
	var pattern = make([]byte, 0, len(line))
	for i, c := range line {
		if c == '?' {
			continue
		}
		if !unique[lookup[c]] {
			letterCount++
			pattern = append(pattern, c)
		}
		unique[lookup[c]] = true
		letters = append(letters, i)
	}

	// no letters, single ? pattern is fine
	if letterCount == 0 {
		pattern = pattern[:1]
		copy(pattern, line[:1])
		return pattern
	}

	if letterCount == 1 {
		return pattern
	}

	if letterCount == len(line) {
		return pattern
	}

	// see if the letters fit in these different patterns
	// for a pattern like o??v???y we have
	// 3 letters, ovy, so start with a repeating pattern length 3
	// ovyovyovy. try placing letters until we hit a conflict
nextLetterCount:
	for i := letterCount; i < len(line)+1; i++ {
		// grow the slice
		pattern = pattern[:i]
		clear(pattern[:i])

		for _, letterIndex := range letters {
			patternIndex := letterIndex % i
			if pattern[patternIndex] == 0 || pattern[patternIndex] == line[letterIndex] {
				pattern[patternIndex] = line[letterIndex]
			} else {
				// pattern is bad, go to the next letter
				continue nextLetterCount
			}
		}

		for j := range pattern {
			if pattern[j] == 0 {
				pattern[j] = '?'
			}
		}
		return pattern
	}

	return nil
}

func checkPattern(pattern []byte, line []byte) bool {
	if pattern == nil {
		return false
	}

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
