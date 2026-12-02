package day1

import (
	"bytes"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	hi1, hi2, hi3 := 0, 0, 0

	for elfWeights := range bytes.SplitSeq(bytes.TrimSpace(input), []byte{'\n', '\n'}) {
		total := 0
		for weight := range bytes.Lines(elfWeights) {
			w, _ := advent.Atoi(weight)
			total += w
		}

		// find the top three
		if total > hi1 {
			hi1, hi2, hi3 = total, hi1, hi2
		} else if total > hi2 {
			hi2, hi3 = total, hi2
		} else if total > hi3 {
			hi3 = total
		}
	}

	s1 = hi1
	s2 = hi1 + hi2 + hi3

	return s1, s2, nil
}
