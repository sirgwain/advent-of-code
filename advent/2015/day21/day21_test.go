package day21

import (
	"testing"
)

func Test_runBattle(t *testing.T) {
	tests := []struct {
		name   string
		player combatant
		boss   combatant
		want   bool
	}{
		{
			name:   "sample battle",
			player: combatant{hp: 8, damage: 5, armor: 5},
			boss:   combatant{hp: 12, damage: 7, armor: 2},
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runBattle(tt.player, tt.boss)
			if got != tt.want {
				t.Errorf("runBattle() = %v, want %v", got, tt.want)
			}
		})
	}
}
