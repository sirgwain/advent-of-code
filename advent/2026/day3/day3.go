package day3

import (
	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct{}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	board := advent.BoardFromBytes(input)

	width := len(board[0])

	// search for squares in a grid
	// the following contains two squares
	// #..#
	// .##.
	// .##.
	// #..#
	for y := 0; y < len(board)-1; y++ { // last row will never have squares
		for x := range board[y] {
			if board[y][x] != '#' {
				continue
			}

			// from here, check for a square east/south/southeast
			// but only go as far as the width/height will let us find squares
			for x2 := 1; x2 < min(width-x, width-y); x2++ {
				if board[y][x+x2] == '#' && board[y+x2][x] == '#' && board[y+x2][x+x2] == '#' {
					s1++
				}
			}
		}
	}

	return s1, s2, nil
}
