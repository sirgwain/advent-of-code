package day4

import (
	"fmt"
	"testing"

	"github.com/sirgwain/advent-of-code/advent"
)

func TestDay_Run(t *testing.T) {
	tests := []struct {
		name   string
		wants1 int
		wants2 int
	}{
		{name: "rgbrgbrgbr", wants1: 3, wants2: 3},
		{name: "?rv", wants1: 2, wants2: 2},
		{name: "o??v???y", wants1: 5, wants2: 5},
		{name: "oo??v???y", wants1: 5, wants2: 5},
		{name: "??bg?v??", wants1: 4, wants2: 4},
		{name: "??b?????", wants1: 1, wants2: 1},
		{name: "??", wants1: 1, wants2: 1},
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

func Test_findPattern2(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "ob?v?g", want: "ob?v?g"},
		{name: "vy", want: "vy"},
		{name: "rgbrgbrgbr", want: "rgb"},
		{name: "rbb?", want: "rbb"},
		{name: "?v?y", want: "yv?"},
		{name: "?v??y", want: "yv"},
		{name: "?v???y", want: "?vy"},
		{name: "??v???y", want: "y?v"},
		{name: "o??v???y", want: "o?yv?"},
		{name: "oo??v???y", want: "oo?yv"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findPattern2([]byte(tt.name))
			if string(got) != tt.want {
				t.Errorf("findPattern2() = %s, want %s", string(got), string(tt.want))
			}
		})
	}
}

func Test_checkPattern(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		line    string
		want    bool
	}{
		{name: "rgb repeat", pattern: "rgb", line: "rgbrgbrgbr", want: true},
		{name: "?vr repeat", pattern: "vr", line: "?rv", want: true},
		{name: "o??v???y repeat", pattern: "ovyvo", line: "o??v???y", want: true},
		{name: "o??v???y no repeat", pattern: "ovyv", line: "o??v???y", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			advent.Viz.Enabled = true
			got := checkPattern([]byte(tt.pattern), []byte(tt.line))
			if got != tt.want {
				t.Errorf("checkRepeat() = %v, want %v", got, tt.want)
			}
		})
	}
}
