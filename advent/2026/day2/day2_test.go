package day2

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
		{name: "rybryb", wants1: 16, wants2: 32},
		{name: "vrvbvg", wants1: 21, wants2: 33},
		{name: "obbvb", wants1: 16, wants2: 25},
		{name: "roygbv", wants1: 11, wants2: 31},
		{name: "vbgyor", wants1: 30, wants2: 31},
		{name: "vvvvvv", wants1: 35, wants2: 35},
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
