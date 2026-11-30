package day20

import (
	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	num, _ := advent.Atoi(input)
	// part1 we have a table of houses like this
	//      			house
	//      	1   2   3   4   5   6   7	8
	// elf 	1	10	10	10	10	10	10	10	80
	//		2		20		20		20		20
	//		3			30			30
	//		4				40				40
	//		5					50
	//		6						60
	//		7							70
	//		8								80

	// the house gets presents equal to the sum of their
	// factors (assuming divide by 10)
	numd10 := num / 10
	for i := 1; i < num; i++ {
		if s1 == 0 && sumFactors(i) >= numd10 {
			s1 = i
		}
		if s2 == 0 {
			// each elf delivers 11 presents per num, so 11, 22, 33, 44, 55, etc
			sum := sumFactors2(i)
			if sum >= num {
				s2 = i
			}
		}

		if s2 != 0 && s1 != 0 {
			break
		}
	}

	return s1, s2, nil
}

func sumFactors(num int) (sum int) {
	for i := 1; i <= num/i; i++ {
		if num%i == 0 {
			sum += i
			if i != num/i {
				sum += num / i
			}
		}
	}

	return sum
}

func sumFactors2(house int) (sum int) {
	var elf int
	for elf = 1; elf <= house/elf; elf++ {
		if house%elf == 0 {

			// on part2, elves quit after delivering 50 houses
			// if this is elf 1, don't include this if we are past house 50
			// if this is elf 2, stop delivering after house 100
			// skip both factors, the elf and house/elf factor
			if house/elf <= 50 {
				sum += elf * 11
			}
			factor2 := house / elf
			if elf != factor2 {
				if house/factor2 <= 50 {
					sum += (house / elf) * 11
				}
			}

		}
	}

	return sum
}
