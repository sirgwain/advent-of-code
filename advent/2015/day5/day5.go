package day5

import (
	"bytes"
)

type Day struct {
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	for line := range bytes.Lines(bytes.TrimSpace(input)) {
		if isNice1(line) {
			s1++
		}
		if isNice2(line) {
			s2++
		}
	}

	return s1, s2, nil
}

func isNice1(b []byte) bool {
	vowels := []byte("aeiou")
	numVowels := 0

	if bytes.IndexByte(vowels, b[len(b)-1]) != -1 {
		numVowels++
	}

	hasRepeat := false
	for i := 0; i < len(b)-1; i++ {
		twoChars := string(b[i : i+2])
		switch twoChars {
		case "ab", "cd", "pq", "xy":
			return false
		}
		if bytes.IndexByte(vowels, b[i]) != -1 {
			numVowels++
		}
		hasRepeat = hasRepeat || b[i] == b[i+1]
	}

	if numVowels >= 3 && hasRepeat {
		return true
	}

	return false
}

func isNice2(b []byte) bool {

	pairIndexes := make(map[uint16]int)
	hasSurroundingPair := false
	hasDoublePairs := false
	for i := 0; i < len(b)-1; i++ {
		// build a two byte number from the current character and the next one
		pair := uint16(b[i])<<8 | uint16(b[i+1])
		if j, ok := pairIndexes[pair]; ok {
			if i-j >= 2 {
				hasDoublePairs = true
			}
		} else {
			pairIndexes[pair] = i
		}
		if i+2 < len(b) {
			hasSurroundingPair = hasSurroundingPair || b[i] == b[i+2]
		}
		if hasDoublePairs && hasSurroundingPair {
			return true
		}
	}

	return false
}
