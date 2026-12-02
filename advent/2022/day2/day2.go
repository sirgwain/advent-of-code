package day2

import (
	"fmt"
	"iter"

	"github.com/sirgwain/advent-of-code/advent"
)

const (
	rock     = 1
	paper    = 2
	scissors = 3

	// for part 2, X/Y/Z become lose/draw/win but have the same values
	lose = 1
	draw = 2
	win  = 3
)

type Day struct{}

var lookup = [256]int{
	'A': rock,
	'B': paper,
	'C': scissors,
	'X': lose,
	'Y': draw,
	'Z': win,
}

var beats = [][3]int{
	{},                      // 0 is empty
	{scissors, rock, paper}, // rock beats scissors, ties rock, loses to paper
	{rock, paper, scissors}, // paper beats rock, ties paper, loses to scissors
	{paper, scissors, rock}, // scissors beats paper, ties scissors, loses to rock
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	for l, r := range fieldsSeq(input) {
		if beats[r][0] == l {
			// we win, 6 points
			s1 += 6 + r
		} else if beats[r][1] == l {
			// tied, add our move
			s1 += 3 + r
		} else {
			s1 += r
		}

		// part 2, choose the correct option
		switch r {
		case lose:
			s2 += beats[l][0]
		case draw:
			s2 += 3 + beats[l][1]
		case win:
			s2 += 6 + beats[l][2]
		}

		if advent.Viz.Enabled {
			fmt.Printf("left: %d, right: %d s1: %d, s2: %d\n", l, r, s1, s2)
		}
	}

	return s1, s2, nil
}

// fieldsSeq is a simple sequence parser to parse input like this quickly
// A X
// B Y
func fieldsSeq(line []byte) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i < len(line); i += 4 {
			rpsLeft := lookup[line[i]]
			if rpsLeft > 0 {
				rpsRight := lookup[line[i+2]]
				if !yield(rpsLeft, rpsRight) {
					return
				}
				rpsLeft, rpsRight = 0, 0
			}
		}
	}
}
