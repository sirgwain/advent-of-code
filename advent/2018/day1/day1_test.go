package day1

import (
	"testing"
)

func TestDay_Run(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wants1 int
		wants2 int
	}{
		{name: "1 -1", input: "+1\n-1\n", wants1: 0, wants2: 0},
		{name: "+3, +3, +4, -2, -4 = 10 twice", input: "+3\n+3\n+4\n-2\n-4\n", wants1: 4, wants2: 10},
		{name: "+1, -2, +3, +1 = 2 twice", input: "+1\n-2\n+3\n+1\n", wants1: 3, wants2: 2},
		{name: "-6, +3, +8, +5, -6 = 5 twice", input: "-6\n+3\n+8\n+5\n-6\n", wants1: 4, wants2: 5},
		{name: "+7, +7, -2, -7, -4 = 14 twice", input: "+7\n+7\n-2\n-7\n-4\n", wants1: 1, wants2: 14},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d Day
			gots1, gots2, _ := d.Run([]byte(tt.input))
			if gots1 != tt.wants1 {
				t.Errorf("Run() s1 = %v, want %v", gots1, tt.wants1)
			}
			if gots2 != tt.wants2 {
				t.Errorf("Run() s2 = %v, want %v", gots2, tt.wants2)
			}
		})
	}
}
