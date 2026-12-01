package day5

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/charmbracelet/lipgloss"
	"github.com/sirgwain/advent-of-code/advent"
	"github.com/sirgwain/advent-of-code/advent/color"
)

type Day struct {
}

var correctResultStyle = lipgloss.NewStyle().Foreground(color.StrongLimeGreen40)
var incorrectResultStyle = lipgloss.NewStyle().Foreground(color.LightRed9)
var SolutionStyle = lipgloss.NewStyle().Foreground(color.Aquamarine86)
var numberStyle = lipgloss.NewStyle().Foreground(color.PinkSalmon211)

type data struct {
	orderingRules [][2]int
	pageUpdates   [][]int
}

type orderKey struct {
	before int
	after  int
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	rulesBytes, pagesBytes, _ := bytes.Cut(bytes.TrimSpace(input), []byte("\n\n"))

	// rules are like
	// 53|62
	// 43|48
	var inp data
	inp.orderingRules = make([][2]int, (len(rulesBytes)+1)/len("12|34\n"))

	count := 0
	for i := 0; i < len(rulesBytes); i++ {
		num1 := advent.AtoiFixed2(rulesBytes[i:])
		num2 := advent.AtoiFixed2(rulesBytes[i+3:])
		inp.orderingRules[count][0] = num1
		inp.orderingRules[count][1] = num2
		count++
		i += len("12|34")
	}

	// pages are comma separated 2 digit numbers
	//
	// 71,31,35,38,58,83,43,67,11,45,32
	// 32,99,27,62,48,64,46,98,14
	count = 0
	inp.pageUpdates = make([][]int, bytes.Count(pagesBytes, []byte("\n"))+1)
	for line := range bytes.Lines(pagesBytes) {
		// 2 digits and a comma
		inp.pageUpdates[count] = make([]int, (len(line)+1)/3)
		updateCount := 0
		for i := 0; i < len(line); i++ {
			inp.pageUpdates[count][updateCount] = advent.AtoiFixed2(line[i:])
			updateCount++
			i += len("12")
		}
		count++
	}

	// make a map of before and after page rules
	rules := make(map[orderKey]bool, len(inp.orderingRules))
	for _, rule := range inp.orderingRules {
		rules[orderKey{rule[0], rule[1]}] = true
	}

	s1 = part1(inp, rules)
	s2 = part2(inp, rules)

	return s1, s2, nil
}

func part1(d data, rules map[orderKey]bool) int {

	var valids [][]int
	for _, update := range d.pageUpdates {
		valid, badRule := eval(update, rules)

		if valid {
			valids = append(valids, update)
			if advent.Viz.Enabled {
				fmt.Printf("%s %v\n", correctResultStyle.Render("valid"), update)
			}
		} else {
			if advent.Viz.Enabled {
				fmt.Printf("%s %v - %v\n", incorrectResultStyle.Render("invalid"), update, badRule)
			}
		}
	}

	totalMids := 0
	numValid := len(valids)
	for _, update := range valids {
		mid := update[len(update)/2]
		totalMids += mid
	}

	if advent.Viz.Enabled {
		fmt.Printf("numValid: %s, total mids: %s\n", numberStyle.Render(strconv.Itoa(numValid)), SolutionStyle.Render(strconv.Itoa(totalMids)))
	}
	return totalMids
}

func part2(input data, rules map[orderKey]bool) int {
	var invalids [][]int
	for _, update := range input.pageUpdates {
		valid, _ := eval(update, rules)

		if !valid {
			invalids = append(invalids, update)
		}
	}

	if advent.Viz.Enabled {
		fmt.Printf("Fixing bad pages...\n\n")
	}

	// sort the invalids
	numInvalid := len(invalids)
	totalMids := 0
	for _, update := range invalids {
		if advent.Viz.Enabled {
			fmt.Printf("%s %v => ", incorrectResultStyle.Render("invalid"), update)
		}
		for {
			valid, _ := eval(update, rules)
			if valid {
				break
			}
			// not good yet, repair it
			repair(update, rules)
		}

		if advent.Viz.Enabled {
			fmt.Printf("%v %s\n", update, correctResultStyle.Render("valid"))
		}
		mid := update[len(update)/2]
		totalMids += mid
	}

	if advent.Viz.Enabled {
		fmt.Printf("Num Invalid: %s, total mids: %s\n", numberStyle.Render(strconv.Itoa(numInvalid)), SolutionStyle.Render(strconv.Itoa(totalMids)))
	}

	return totalMids
}

func eval(update []int, rules map[orderKey]bool) (bool, *orderKey) {
	for i, page := range update {
		if i < len(update)-1 {
			// for 75,47,61,53,29
			// 47 must not come before 75
			rule := orderKey{update[i+1], page}
			if rules[rule] {
				return false, &rule
			}
		}
		if i > 0 {
			// for 75,47,61,53,29 if on page 47
			// 47 must no come before 75
			rule := orderKey{page, update[i-1]}
			if rules[rule] {
				return false, &rule
			}
		}
	}
	return true, nil
}

func repair(update []int, rules map[orderKey]bool) {
	for i, page := range update {
		if i < len(update)-1 {
			// for
			// 97|75
			// 75,97,47,61,53
			// 97 must come before 75, so swap them
			rule := orderKey{update[i+1], page}
			if rules[rule] {
				update[i], update[i+1] = update[i+1], update[i]
			}
		}
		if i > 0 {
			// for
			// 29|13
			// 61,13,29
			// 29 comes before 13, so swap them
			rule := orderKey{page, update[i-1]}
			if rules[rule] {
				update[i], update[i-1] = update[i-1], update[i]
			}
		}
	}
}
