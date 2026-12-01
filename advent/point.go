package advent

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

func (p Point) String() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

func PointFromBytes(b []byte) (Point, error) {

	xy := bytes.Split(b, []byte(","))
	x, err := strconv.Atoi(string(xy[0]))
	if err != nil {
		return Point{}, fmt.Errorf("failed to parse %s %v", string(b), err)
	}
	y, err := strconv.Atoi(string(xy[1]))
	if err != nil {
		return Point{}, fmt.Errorf("failed to parse %s %v", string(b), err)
	}

	return Point{x, y}, nil
}

func PointFromString(s string) (Point, error) {

	xy := strings.Split(s, ",")
	x, err := strconv.Atoi(xy[0])
	if err != nil {
		return Point{}, fmt.Errorf("failed to parse %s %v", s, err)
	}
	y, err := strconv.Atoi(xy[1])
	if err != nil {
		return Point{}, fmt.Errorf("failed to parse %s %v", s, err)
	}

	return Point{x, y}, nil
}
