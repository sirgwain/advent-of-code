package day5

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
		{name: "[9] [*9] [/2] [1->9] [oct] [bksp]", wants1: 4268, wants2: 35332647},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			advent.Viz.Enabled = true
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

func Test_button_press(t *testing.T) {
	tests := []struct {
		btn  button
		name string
		num  int
		want int
	}{
		{name: "1 [4] = 14", btn: button{op: opNone, num: 4}, num: 1, want: 14},
		{name: "3 [/2] = 1", btn: button{op: opDiv, num: 2}, num: 3, want: 1},
		{name: "4 [/2] = 2", btn: button{op: opDiv, num: 2}, num: 4, want: 2},
		{name: "4 [*2] = 8", btn: button{op: opMul, num: 2}, num: 4, want: 8},
		{name: "1 [bksp] = 0", btn: button{op: opBksp}, num: 1, want: 0},
		{name: "10 [bksp] = 1", btn: button{op: opBksp}, num: 10, want: 1},
		{name: "12 [1->9] = 92", btn: button{num: 1, op: opReplace, replacement: 9}, num: 12, want: 92},
		{name: "0 [0->2] = 2", btn: button{num: 0, op: opReplace, replacement: 2}, num: 0, want: 2},
		{name: "11 [1->2] = 22", btn: button{num: 1, op: opReplace, replacement: 2}, num: 11, want: 22},
		{name: "123 [oct] = 173", btn: button{op: opOct}, num: 123, want: 173},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.btn.press(tt.num)
			if got != tt.want {
				t.Errorf("press() %s = %v, want %v", tt.btn.String(), got, tt.want)
			}
		})
	}
}
