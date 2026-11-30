package day21

import (
	"bytes"
	"fmt"
	"math"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

type itemType byte

const (
	itWeapon itemType = iota
	itArmor
	itRing
)

type item struct {
	name   string
	typ    itemType
	cost   byte
	damage byte
	armor  byte
}

func (i item) String() string {
	return fmt.Sprintf("%s c: %d d: %d a: %d", i.name, i.cost, i.damage, i.armor)
}

type combatant struct {
	hp     int8
	damage byte
	armor  byte
}

var weaponItems = []item{
	// weapons
	{name: "Dagger", typ: itWeapon, cost: 8, damage: 4},
	{name: "Shortsword", typ: itWeapon, cost: 10, damage: 5},
	{name: "Warhammer", typ: itWeapon, cost: 25, damage: 6},
	{name: "Longsword", typ: itWeapon, cost: 40, damage: 7},
	{name: "Greataxe", typ: itWeapon, cost: 74, damage: 8},
}

var armorItems = []item{
	// armor
	{name: "None", typ: itArmor, cost: 0, armor: 0}, // armor is optional
	{name: "Leather", typ: itArmor, cost: 13, armor: 1},
	{name: "Chainmail", typ: itArmor, cost: 31, armor: 2},
	{name: "Splintmail", typ: itArmor, cost: 53, armor: 3},
	{name: "Bandedmail", typ: itArmor, cost: 75, armor: 4},
	{name: "Platemail", typ: itArmor, cost: 102, armor: 5},
}

var ringItems = []item{
	// rings
	{name: "Damage +1", cost: 25, damage: 1, armor: 0},
	{name: "Damage +2", cost: 50, damage: 2, armor: 0},
	{name: "Damage +3", cost: 100, damage: 3, armor: 0},
	{name: "Defense +1", cost: 20, damage: 0, armor: 1},
	{name: "Defense +2", cost: 40, damage: 0, armor: 2},
	{name: "Defense +3", cost: 80, damage: 0, armor: 3},
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	// input like
	// Hit Points: 103
	// Damage: 9
	// Armor: 2

	hpStart := bytes.IndexByte(input, ':')
	dmgStart := hpStart + 1 + bytes.IndexByte(input[hpStart+1:], ':')
	armorStart := dmgStart + 1 + bytes.IndexByte(input[dmgStart+1:], ':')
	hp, _ := advent.Atoi(input[hpStart+2:])
	damage, _ := advent.Atoi(input[dmgStart+2:])
	armor, _ := advent.Atoi(input[armorStart+2:])

	boss := combatant{hp: int8(hp), damage: byte(damage), armor: byte(armor)}
	bestCost := math.MaxInt
	worstCost := 0

	for _, w := range weaponItems {
		for _, a := range armorItems {
			// 0 - 2 rings
			var rings [2]item

			// run with 0 rings
			if cost, ok := runBattleWithItems(w, a, rings, boss); ok {
				if cost < bestCost {
					bestCost = cost
					if advent.Viz.Enabled {
						fmt.Printf("w: %s (%d), a: %s (%d), c: %d\n", w.name, w.damage, a.name, a.armor, cost)
					}
				}
			} else {
				worstCost = max(worstCost, cost)
			}

			// run with 1 ring
			for _, r := range ringItems {
				rings[0] = r
				if cost, ok := runBattleWithItems(w, a, rings, boss); ok {
					if cost < bestCost {
						bestCost = cost
						if advent.Viz.Enabled {
							fmt.Printf("w: %s (%d), a: %s (%d), r: %s, c: %d\n", w.name, w.damage, a.name, a.armor, r.name, cost)
						}
					}
				} else {
					worstCost = max(worstCost, cost)
				}
			}

			// run with 2 rings
			for i, r := range ringItems {
				for j := i + 1; j < len(ringItems); j++ {
					rings[0] = r
					rings[1] = ringItems[j]

					if cost, ok := runBattleWithItems(w, a, rings, boss); ok {
						if cost < bestCost {
							bestCost = cost
							if advent.Viz.Enabled {
								fmt.Printf("w: %s (%d), a: %s (%d), r1: %s, r2: %s, c: %d\n", w.name, w.damage, a.name, a.armor, rings[0].name, rings[1].name, cost)
							}
						}
					} else {
						worstCost = max(worstCost, cost)
					}
				}
			}

		}
	}

	s1 = bestCost
	s2 = worstCost

	return s1, s2, nil
}

// runBattle runs a battle until someone gets to 0 hp
func runBattle(player, boss combatant) bool {
	for player.hp > 0 {
		boss.hp -= max(1, int8(player.damage-boss.armor))
		if boss.hp <= 0 {
			break
		}
		player.hp -= max(1, int8(boss.damage-player.armor))
	}

	return player.hp > 0
}

func runBattleWithItems(w, a item, rings [2]item, boss combatant) (int, bool) {
	// if advent.Viz.Enabled {
	// 	fmt.Printf("trying w: %s, a: %s ", w.name, a.name)
	// 	for i, r := range rings {
	// 		fmt.Printf("r%d: %s ", i, r.name)
	// 	}
	// 	fmt.Println()
	// }
	player := combatant{
		hp:     100,
		damage: w.damage,
		armor:  a.armor,
	}
	cost := int(w.cost) + int(a.cost)
	for _, r := range rings {
		player.armor += r.armor
		player.damage += r.damage
		cost += int(r.cost)
	}
	// if cost < bestCost {
	return cost, runBattle(player, boss)

}
