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
	for i := 1; i < numd10; i++ {
		if sumFactors(i) >= numd10 {
			s1 = i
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
