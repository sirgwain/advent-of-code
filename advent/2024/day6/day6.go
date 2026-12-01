package day6

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

var (
	guardStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("211"))
	obstacleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	pathStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("202"))

	renderedPath     = pathStyle.Render("X")
	renderedObstacle = obstacleStyle.Render("#")
)

type day6Board struct {
	advent.Point
	board         [][]byte
	direction     advent.Direction
	vistedSquares int
	obstaclesHit  map[advent.PositionDirection]int
	complete      bool
	cycle         bool
	onMove        func()
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	board := advent.BoardFromBytes(input)

	// part 1
	startX, startY := advent.FindValue(board, '^')
	b := day6Board{board: board, X: startX, Y: startY, direction: advent.DirectionUp, vistedSquares: 1, obstaclesHit: make(map[advent.PositionDirection]int)}
	b = b.duplicate()
	b.runBoard()

	if b.complete {
		s1 = b.vistedSquares
		if advent.Viz.Enabled {
			fmt.Printf("%s\n\n", b.boardView())
		}
	}

	// part 2
	b = day6Board{board: board, X: startX, Y: startY, direction: advent.DirectionUp, vistedSquares: 1, obstaclesHit: make(map[advent.PositionDirection]int)}
	initialRun := b.duplicate()
	initialRun.runBoard()

	// add an obstacle in every visited square except the start
	obstacles := make([]advent.Point, 0, initialRun.vistedSquares-1)

	for y := 0; y < len(initialRun.board); y++ {
		for x := 0; x < len(initialRun.board[y]); x++ {
			if y == startY && x == startX {
				continue
			}
			if initialRun.board[y][x] != '.' && initialRun.board[y][x] != '#' {
				// path, add an obstacle here
				obstacles = append(obstacles, advent.Point{X: x, Y: y})
			}
		}
	}

	cycleBoards := make([]day6Board, 0)
	for _, obstacle := range obstacles {
		testBoard := b.duplicate()
		testBoard.board[obstacle.Y][obstacle.X] = '#'

		testBoard.runBoard()

		if testBoard.cycle {
			testBoard.board[obstacle.Y][obstacle.X] = 'O'
			cycleBoards = append(cycleBoards, testBoard)
		}
	}

	s2 = len(cycleBoards)

	return s1, s2, nil
}

func (b *day6Board) duplicate() day6Board {
	dup := *b
	dup.obstaclesHit = make(map[advent.PositionDirection]int)
	dup.board = advent.Duplicate2DSlice(b.board)
	return dup
}

func (b *day6Board) runBoard() {
	for {
		b.moveGuard()
		if b.onMove != nil {
			b.onMove()
		}
		if b.cycle {
			break
		}
		if b.complete {
			break
		}
	}
}

func (b *day6Board) moveGuard() {
	var x, y int

	switch b.direction {
	case advent.DirectionUp:
		y = -1
	case advent.DirectionRight:
		x = 1
	case advent.DirectionDown:
		y = 1
	case advent.DirectionLeft:
		x = -1
	}

	nextPosition := advent.Point{
		X: b.X + x,
		Y: b.Y + y,
	}

	if nextPosition.Y < 0 || nextPosition.Y == len(b.board) {
		// at edge, no more moves
		b.complete = true
		return
	}

	if nextPosition.X < 0 || nextPosition.X == len(b.board[b.Y]) {
		// at edge, no more moves
		b.complete = true
		return
	}

	nextSquare := advent.GetBoardValue(nextPosition.X, nextPosition.Y, b.board)

	if nextSquare == '#' {
		// obstacle, turn
		key := advent.PositionDirection{
			Point:     nextPosition,
			Direction: b.direction,
		}
		if hits := b.obstaclesHit[key]; hits > 0 {
			// we've hit this obstacle from this direction before, we're in a loop
			b.cycle = true
			return
		}
		b.obstaclesHit[key]++
		b.direction = b.direction.TurnRight()
		return
	}

	// check if we have been here before
	if nextSquare == '.' {
		b.vistedSquares = b.vistedSquares + 1
	}

	// move the guardq
	b.board[b.Y][b.X] = 'X'
	b.Y = b.Y + y
	b.X = b.X + x
	b.board[b.Y][b.X] = byte(b.direction.GetChar())
}

func (b *day6Board) boardView() string {
	guard := b.direction.GetChar()
	renderedGuard := guardStyle.Render(string(guard))

	var sb strings.Builder
	for _, line := range b.board {
		for _, r := range line {
			switch r {
			case 'X':
				sb.WriteString(renderedPath)
			case '#':
				sb.WriteString(renderedObstacle)
			case byte(guard):
				sb.WriteString(renderedGuard)
			default:
				sb.WriteByte(r)
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
