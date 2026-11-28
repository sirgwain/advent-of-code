package day1

import (
	"fmt"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	foundRepeat := false

	num := 0
	sign := 1
	i := 0
	var nums [1000]int
	freqs := make(map[int]struct{}, 150_000)
	freqs[0] = struct{}{}
	curNum := 0
	for i < len(input) {
		sign = 1
		if input[i] == '-' {
			sign = -1
		}
		i++
		digit := input[i] - '0'
		for digit <= 9 {
			num = num*10 + int(digit)
			i++
			digit = input[i] - '0'
		}

		s1 += num * sign
		if advent.Viz.Enabled {
			// fmt.Printf("%d\n", s1)
			fmt.Printf("%d -> %d\n", num*sign, s1)
		}
		// for part 2, store the frequencies and number list
		if !foundRepeat {
			if _, ok := freqs[s1]; ok {
				s2 = s1 // found a repeat frequency
				foundRepeat = true
			}
			freqs[s1] = struct{}{}
		}
		nums[curNum] = num * sign
		curNum++
		num = 0
		i++
	}

	if advent.Viz.Enabled {
		fmt.Println()
		fmt.Println("part2")
		fmt.Println()
	}

	freq := s1
	for !foundRepeat {
		for i := range curNum {
			freq += nums[i]

			if advent.Viz.Enabled {
				// fmt.Printf("%d\n", freq)
				fmt.Printf("%d -> %d\n", nums[i], freq)
			}

			if _, ok := freqs[freq]; ok {
				s2 = freq // found a repeat frequency
				foundRepeat = true
				break
			}
			freqs[freq] = struct{}{}
		}
	}

	return s1, s2, nil
}
