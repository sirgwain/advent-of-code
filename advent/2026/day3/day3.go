package day3

import (
	"fmt"
	"slices"

	"github.com/charmbracelet/lipgloss"
	"github.com/sirgwain/advent-of-code/advent"
	"github.com/sirgwain/advent-of-code/advent/color"
)

type Day struct{}

var greenSquare = lipgloss.NewStyle().Foreground(color.BrightGreen82).Render("●")

type square struct {
	p1, p2, p3, p4 advent.Point
}

// newSquare creates a new square with sorted points
func newSquare(p1, p2, p3, p4 advent.Point) square {
	points := [4]advent.Point{p1, p2, p3, p4}
	slices.SortStableFunc(points[:], func(p1, p2 advent.Point) int {
		if p1.Y == p2.Y {
			return p1.X - p2.X
		}
		return p1.Y - p2.Y
	})

	return square{p1: points[0], p2: points[1], p3: points[2], p4: points[3]}
}

// boardString renders the square on a width x height grid
func (s square) boardString(width, height int) string {
	board := make([][]byte, height)
	for y := range board {
		board[y] = make([]byte, width)
		for x := range board[y] {
			board[y][x] = '.'
		}
	}

	for _, p := range []advent.Point{s.p1, s.p2, s.p3, s.p4} {
		if p.X >= 0 && p.X < width && p.Y >= 0 && p.Y < height {
			board[p.Y][p.X] = '#'
		}
	}

	return advent.BoardToString(board, drawBoardCell)
}

func drawBoardCell(c byte) string {
	switch c {
	case '#':
		return greenSquare
	}
	return "."
}

var squares []square
var unique map[square]int

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int
	unique = make(map[square]int)
	squares = nil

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
					s := newSquare(
						advent.Point{X: x, Y: y},
						advent.Point{X: x + x2, Y: y},
						advent.Point{X: x, Y: y + x2},
						advent.Point{X: x + x2, Y: y + x2},
					)
					unique[s]++
					squares = append(squares, s)
					if advent.Viz.Enabled {
						fmt.Printf("\n%s\n", s.boardString(width, width))
					}
					s1++
				}
			}
		}
	}

	// part 2, find all squares with rotations
	for y := range board {
		for x := 0; x < len(board[y]); x++ {
			if board[y][x] == '.' {
				continue
			}

			// found a #, check for sqaures some distance away
			dist := max(width-x, width-y)
			for d := 1; d <= dist; d++ {
				squares = append(squares, checkSquare(board, x, y, d)...)
			}
		}
	}

	for _, s := range squares {
		unique[s]++
	}

	s2 = len(unique)

	if advent.Viz.Enabled {
		fmt.Printf("\nBoard\n")
		fmt.Println(advent.BoardToString(board, drawBoardCell))
	}

	return s1, s2, nil
}

// checkSquare
func checkSquare(board [][]byte, x, y, dist int) []square {

	squares := []square{}
	unique := map[square]bool{}
	w, h := len(board[0]), len(board)

	if advent.Viz.Enabled {
		fmt.Printf("board (%d,%d) dist: %d\n", x, y, dist)
		fmt.Println(advent.BoardToString(board, drawBoardCell))
	}
	var p0, p1, p2, p3 advent.Point
	p0 = advent.Point{X: x, Y: y}

	// we already have a # at square x,y so check the other 3
	// corners
	check := func(p1, p2, p3 advent.Point) int {
		if advent.GetBoardValue(p1.X, p1.Y, board) == '#' &&
			advent.GetBoardValue(p2.X, p2.Y, board) == '#' &&
			advent.GetBoardValue(p3.X, p3.Y, board) == '#' {
			return 1
		}
		return 0
	}

	// count := 0

	// check all dists between 1 and dist
	for d := 1; d <= dist; d++ {
		// rot right
		// x=2, y=0, dist=3
		// ..#.
		// #...
		// ...#
		// .#..
		//
		// for rotations where dist=3 and d=1
		// p1: (3,2) p2: (0,1) p3=p1+p2 (1,3) - rot right
		p1 = advent.Point{X: x + d, Y: y + (dist - d)}
		p2 = advent.Point{X: x - (dist - d), Y: y + d}
		p3 = advent.Point{X: p1.X + p2.X - x, Y: p1.Y + p2.Y - y}
		found := check(
			p1,
			p2,
			p3,
		)
		if found > 0 {
			s := newSquare(p0, p1, p2, p3)
			if _, ok := unique[s]; !ok {
				unique[s] = true
				squares = append(squares, s)

				if advent.Viz.Enabled {
					fmt.Println("rot right")
					fmt.Println(newSquare(p0, p1, p2, p3).boardString(w, h))
				}
			}
		}

		// rot left
		// x=1, y=0, dist=3
		// .#..
		// ...#
		// #...
		// ..#.
		//
		// p1: (3,1) p2: (0,2) p3=p1+p2 (2,3) - rot left
		p1 = advent.Point{X: x + (dist - d), Y: y + d}
		p2 = advent.Point{X: x - d, Y: y + (dist - d)}
		p3 = advent.Point{X: p1.X + p2.X - x, Y: p1.Y + p2.Y - y}
		found = check(
			p1,
			p2,
			p3,
		)
		if found > 0 {
			s := newSquare(p0, p1, p2, p3)
			if _, ok := unique[s]; !ok {
				unique[s] = true
				squares = append(squares, s)

				if advent.Viz.Enabled {
					fmt.Println("rot left ")
					fmt.Println(newSquare(p0, p1, p2, p3).boardString(w, h))
				}
			}
		}
		// }
	}

	return squares
}
