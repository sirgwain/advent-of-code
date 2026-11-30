package day20

import (
	"testing"
)

func TestDay_Run(t *testing.T) {
	tests := []struct {
		name   string
		wants1 int
		wants2 int
	}{
		{name: "100", wants1: 6, wants2: 132},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Day{}
			gots1, gots2, _ := d.Run([]byte(tt.name))
			if gots1 != tt.wants1 {
				t.Errorf("Day.Run() gots1 = %v, wants1 %v", gots1, tt.wants1)
			}
			if gots2 != tt.wants2 {
				t.Errorf("Day.Run() gots2 = %v, wants2 %v", gots2, tt.wants2)
			}
		})
	}
}
