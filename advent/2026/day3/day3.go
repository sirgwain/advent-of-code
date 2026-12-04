package day3

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/sirgwain/advent-of-code/advent"
	"github.com/sirgwain/advent-of-code/advent/color"
)

type Day struct{}

var graySquare = lipgloss.NewStyle().Foreground(color.Gray8).Render("█")
var greenSquare = lipgloss.NewStyle().Foreground(color.BrightGreen82).Render("●")

func drawBoardCell(c byte) string {
	switch c {
	case '#':
		return greenSquare
	case 'X':
		return graySquare
	}
	return "."
}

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
			if board[y][x] == '.' {
				continue
			}

			// from here, check for a square east/south/southeast
			// but only go as far as the width/height will let us find squares
			for x2 := 1; x2 < min(width-x, width-y); x2++ {
				if board[y][x+x2] != '.' && board[y+x2][x] != '.' && board[y+x2][x+x2] != '.' {
					s1++
				}
			}
		}
	}

	// part 2, find all squares using a circle raster drawing algorithm
	// to see if #'s lie on the circle
	for y := 1; y < len(board)-1; y++ {
		for x := 1; x < len(board)-1; x++ {
			r := min(x, y)
			s2 += circleMidpointSquares(board, x, y, r)
		}
	}

	s2 += s1

	if advent.Viz.Enabled {
		fmt.Println(advent.BoardToString(board, drawBoardCell))
	}

	return s1, s2, nil
}

// circlePointsSquares returns the number of rotated squares on the circle
func circlePointsSquares(board [][]byte, cx, cy, x, y int) int {

	if x == 0 {
		if advent.GetBoardValue(cx, cy+y, board) != '#' {
			return 0
		}
		if advent.GetBoardValue(cx, cy-y, board) != '#' {
			return 0
		}
		if advent.GetBoardValue(cx+y, cy, board) != '#' {
			return 0
		}
		if advent.GetBoardValue(cx-y, cy, board) != '#' {
			return 0
		}
		return 1
	} else if x == y {
		if advent.GetBoardValue(cx+x, cy+y, board) != '#' {
			return 0
		}
		if advent.GetBoardValue(cx-x, cy+y, board) != '#' {
			return 0
		}
		if advent.GetBoardValue(cx+x, cy-y, board) != '#' {
			return 0
		}
		if advent.GetBoardValue(cx-x, cy-y, board) != '#' {
			return 0
		}
		return 1
	} else if x < y {
		count := 0

		// assume we start here:
		// ..#..
		// .....
		// #...#
		// .....
		// ..#..

		// check for this rotation
		// .#...
		// ....#
		// .....
		// #....
		// ...#.
		if advent.GetBoardValue(cx+x, cy+y, board) == '#' &&
			advent.GetBoardValue(cx-x, cy-y, board) == '#' &&
			advent.GetBoardValue(cx-y, cy+x, board) == '#' &&
			advent.GetBoardValue(cx+y, cy-x, board) == '#' {
			count++
		}

		// check for this rotation
		//...#.
		//#....
		//.....
		//....#
		//.#...
		if advent.GetBoardValue(cx-x, cy+y, board) == '#' &&
			advent.GetBoardValue(cx+x, cy-y, board) == '#' &&
			advent.GetBoardValue(cx+y, cy+x, board) == '#' &&
			advent.GetBoardValue(cx-y, cy-x, board) == '#' {
			count++
		}

		return count
	}

	return 0
}

// circleMidpointSquares counts squares from a midpoint in a radius
func circleMidpointSquares(board [][]byte, xCenter, yCenter, radius int) int {
	x, y := 0, radius
	d := 1 - radius

	count := 0
	for x <= y {
		count += circlePointsSquares(board, xCenter, yCenter, x, y)
		x++

		if d < 0 {
			d += 2*x + 1
		} else {
			y--
			d += 2*(x-y) + 1
		}
	}
	return count
}
