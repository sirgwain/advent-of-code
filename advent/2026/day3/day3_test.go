package day3

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/sirgwain/advent-of-code/advent"
)

func TestDay_Run(t *testing.T) {
	tests := []struct {
		name   string
		board  string
		wants1 int
		wants2 int
	}{

		{
			name: "smallest square",
			board: `
			##.
			##.
			...
				`,
			wants1: 1, wants2: 1},
		{
			name: "3x3 rotated lower right",
			board: `
			.......
			.......
			.......
			...#...
			.....#.
			..#....
			....#..
			`,
			wants1: 0, wants2: 1},

		{
			name: "3x3 cross",
			board: `
			.#.
			#.#
			.#.
			`,
			wants1: 0, wants2: 1},

		{
			name: "5x5 cross",
			board: `
			..#..
			.....
			#...#
			.....
			..#..
			`,
			wants1: 0, wants2: 1},
		{
			name: "5x5 rotate right",
			board: `
			...#.
			#....
			.....
			....#
			.#...
			`,
			wants1: 0, wants2: 1},
		{
			name: "5x5 rotate left",
			board: `
			.#...
			....#
			.....
			#....
			...#.
			`,
			wants1: 0, wants2: 1},
		{
			name: "7x7 cross",
			board: `
			...#...
			.......
			.......
			#.....#
			.......
			.......
			...#...
			`,
			wants1: 0, wants2: 1},
		{
			name: "4x4 square",
			board: `
			#..#
			....
			....
			#..#
			`,
			wants1: 1, wants2: 1},

		{
			name: "4x4 rot left",
			board: `
			.#..
			...#
			#...
			..#.
			`,
			wants1: 0, wants2: 1},
		{
			name: "4x4 rot right",
			board: `
			..#.
			#...
			...#
			.#..
			`,
			wants1: 0, wants2: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			advent.Viz.Enabled = true
			d := &Day{}
			var board [][]byte
			for l := range strings.Lines(strings.TrimSpace(tt.board)) {
				board = append(board, []byte(strings.TrimSpace(l)))
			}

			gots1, gots2, _ := d.Run(bytes.Join(board, []byte{'\n'}))
			if gots1 != tt.wants1 {
				t.Errorf("Day.Run() gots1 = %v, wants1 %v", gots1, tt.wants1)
			}
			if gots2 != tt.wants2 {
				t.Errorf("Day.Run() gots2 = %v, wants2 %v", gots2, tt.wants2)
			}
			fmt.Println()
		})
	}
}

func Test_checkSquare(t *testing.T) {
	tests := []struct {
		name  string
		board string
		x     int
		y     int
		dist  int
		want  int
	}{
		{
			name: "2x2 square",
			board: `
			##
			##
			`,
			x: 0, y: 0, dist: 1,
			want: 1,
		},
		{
			name: "3x3 square",
			board: `
			#.#
			...
			#.#
			`,
			x: 0, y: 0, dist: 2,
			want: 1,
		},
		{
			name: "4x4 square",
			board: `
			#..#
			....
			....
			#..#
			`,
			x: 0, y: 0, dist: 3,
			want: 1,
		},
		{
			name: "3x3 cross",
			board: `
			.#.
			#.#
			.#.
			`,
			x: 1, y: 0, dist: 2,
			want: 1,
		},
		{
			name: "4x4 square",
			board: `
			#..#
			....
			....
			#..#
			`,
			x: 0, y: 0, dist: 3,
			want: 1,
		},
		{
			name: "4x4 rotated left",
			board: `
			.#..
			...#
			#...
			..#.
			`,
			x: 1, y: 0, dist: 3,
			want: 1,
		},
		{
			name: "4x4 rotated right",
			board: `
			..#.
			#...
			...#
			.#..
			`,
			x: 2, y: 0, dist: 3,
			want: 1,
		},
		{
			name: "5x5 cross",
			board: `
			..#..
			.....
			#...#
			.....
			..#..
			`,
			x: 2, y: 0, dist: 4,
			want: 1,
		},
		{
			name: "5x5 rot right",
			board: `
			...#.
			#....
			.....
			....#
			.#...
			`,
			x: 3, y: 0, dist: 4,
			want: 1,
		},
		{
			name: "5x5 rot left",
			board: `
			.#...
			....#
			.....
			#....
			...#.
			`,
			x: 1, y: 0, dist: 4,
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var board [][]byte
			for l := range strings.Lines(strings.TrimSpace(tt.board)) {
				board = append(board, []byte(strings.TrimSpace(l)))
			}
			got := checkSquare(board, tt.x, tt.y, tt.dist)
			if len(got) != tt.want {
				t.Errorf("checkSquare() = %v, want %v", got, tt.want)
			}
		})
	}
}
