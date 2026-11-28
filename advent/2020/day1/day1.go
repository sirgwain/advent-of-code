package day1

import (
	"slices"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	numbers := slices.Collect(advent.NumberFieldsSeq(input))

find2020:
	for i, n1 := range numbers {
		for j := i + 1; j < len(numbers); j++ {
			n2 := numbers[j]
			if s1 == 0 && n1+n2 == 2020 {
				s1 = n1 * n2
				if s2 != 0 {
					break find2020
				}
			}
			if s2 == 0 {
				for k := j + 1; k < len(numbers); k++ {
					n3 := numbers[k]
					if n1+n2+n3 == 2020 {
						s2 = n1 * n2 * n3
						if s1 != 0 {
							break find2020
						}
					}
				}
			}
		}
	}

	return s1, s2, nil
}
