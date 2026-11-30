package day2

import (
	"bytes"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	for line := range bytes.Lines(bytes.TrimSpace(input)) {
		// input is like
		// 2x3x4
		l, size1 := advent.Atoi(line)
		w, size2 := advent.Atoi(line[size1+1:])
		h, _ := advent.Atoi(line[size1+size2+2:])

		s1 += wrappingPaperSqFt(l, w, h)
		s2 += ribbonLength(l, w, h)
	}

	return s1, s2, nil
}

func wrappingPaperSqFt(l, w, h int) int {
	return 2*l*w + 2*w*h + 2*h*l + min(l*w, w*h, l*h)
}

func ribbonLength(l, w, h int) int {
	vol := l * w * h
	shortestSide := min(l+w, l+h, w+h)
	return shortestSide*2 + vol
}
