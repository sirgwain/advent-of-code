package advent

import (
	"fmt"
	"slices"
)

// clockwise directions
type Direction int

const (
	DirectionUp Direction = iota
	DirectionRight
	DirectionDown
	DirectionLeft
	DirectionUpRight
	DirectionDownRight
	DirectionDownLeft
	DirectionUpLeft
)

var CardinalDirections = []Direction{
	DirectionUp,
	DirectionRight,
	DirectionDown,
	DirectionLeft,
}

const (
	SideUp    = 0x01
	SideRight = 0x02
	SideDown  = 0x04
	SideLeft  = 0x08
)

type PositionDirection struct {
	Point
	Direction Direction
}

// turn 90 degrees right
func (d Direction) TurnRight() Direction {
	switch d {
	case DirectionUp:
		return DirectionRight
	case DirectionRight:
		return DirectionDown
	case DirectionDown:
		return DirectionLeft
	case DirectionLeft:
		return DirectionUp
	}

	return d
}

func (d Direction) OffsetMultiplier() (x, y int) {
	switch d {
	case DirectionUp:
		return 0, -1
	case DirectionRight:
		return 1, 0
	case DirectionDown:
		return 0, 1
	case DirectionLeft:
		return -1, 0
	case DirectionUpRight:
		return 1, -1
	case DirectionDownRight:
		return 1, 1
	case DirectionDownLeft:
		return -1, 1
	case DirectionUpLeft:
		return -1, -1
	}
	return 0, 0
}

func DirectionFromOffset(offset Point) Direction {
	switch offset {
	case Point{0, -1}:
		return DirectionUp
	case Point{1, 0}:
		return DirectionRight
	case Point{0, 1}:
		return DirectionDown
	case Point{-1, 0}:
		return DirectionLeft
	case Point{1, -1}:
		return DirectionUpRight
	case Point{1, 1}:
		return DirectionDownRight
	case Point{-1, 1}:
		return DirectionDownLeft
	case Point{-1, -1}:
		return DirectionUpLeft
	}
	panic(fmt.Sprintf("invalid offset %v", offset))
}

func (d Direction) GetChar() rune {
	switch d {
	case DirectionUp:
		return '^'
	case DirectionRight:
		return '>'
	case DirectionDown:
		return 'v'
	case DirectionLeft:
		return '<'
	case DirectionUpRight:
		return '↗'
	case DirectionDownRight:
		return '↘'
	case DirectionDownLeft:
		return '↙'
	case DirectionUpLeft:
		return '↖'
	}

	return ' '
}

func (d Direction) MinTurns(other Direction) int {
	dIndex := slices.Index(CardinalDirections, d)
	otherIndex := slices.Index(CardinalDirections, other)
	if otherIndex > dIndex {
		return min(2, otherIndex-dIndex)
	}
	return min(2, dIndex-otherIndex)
}

func (d Direction) String() string {
	c := d.GetChar()
	if c == ' ' {
		return ""
	}
	return string(c)
}
