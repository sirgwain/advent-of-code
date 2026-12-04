package day3

import (
	"fmt"
	"testing"
)

func TestDay_Run(t *testing.T) {
	tests := []struct {
		name   string
		wants1 int
		wants2 int
	}{
		// smallest square
		{name: `
##.
##.
...
		`,
			wants1: 1, wants2: 1},
		// r=1 rotated square 0
		{name: `
.#.
#.#
.#.
`,
			wants1: 0, wants2: 1},

		// r=2 rotated square 0
		{name: `
..#..
.....
#...#
.....
..#..
`,
			wants1: 0, wants2: 1},
		// r=2 rotated square +1
		{name: `
...#.
#....
.....
....#
.#...
		`,
			wants1: 0, wants2: 1},
		// r=2 rotated square -1
		{name: `
.#...
....#
.....
#....
...#.
		`,
			wants1: 0, wants2: 1},
		// r=3 rotated square 0
		{name: `
...#...
.......
.......
#.....#
.......
.......
...#...
		`,
			wants1: 0, wants2: 1},
		// r=1.5 square
		{name: `
#..#
....
....
#..#
`,
			wants1: 0, wants2: 1},

		// r=1.5 rotated square -1
		{name: `
.#..
...#
#...
..#.
`,
			wants1: 0, wants2: 1},
		// r=1.5 rotated square 1
		{name: `
..#.
#...
...#
.#..
`,
			wants1: 0, wants2: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// advent.Viz.Enabled = true
			d := &Day{}
			gots1, gots2, _ := d.Run([]byte(tt.name))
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
