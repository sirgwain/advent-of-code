package day5

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct{}

type op byte

const (
	opNone op = iota
	opMul
	opDiv
	opOct
	opBksp
	opReplace
)

type button struct {
	num         byte
	op          op
	replacement byte
}

func (b button) String() string {
	switch b.op {
	case opNone:
		return fmt.Sprintf("[%d]", b.num)
	case opMul:
		return fmt.Sprintf("[*%d]", b.num)
	case opDiv:
		return fmt.Sprintf("[/%d]", b.num)
	case opOct:
		return "[oct]"
	case opBksp:
		return "[bksp]"
	case opReplace:
		return fmt.Sprintf("[%d->%d]", b.num, b.replacement)
	}
	return "unknown"
}

func (b button) press(num int) int {
	var n int
	switch b.op {
	case opNone:
		n = num*10 + int(b.num)
	case opMul:
		n = num * int(b.num)
	case opDiv:
		n = num / int(b.num)
	case opOct:
		n = toOctal(num)
	case opBksp:
		n = num / 10
	case opReplace:
		rep, _ := advent.Atoi(bytes.ReplaceAll([]byte(strconv.Itoa(num)), []byte{b.num + '0'}, []byte{b.replacement + '0'}))
		n = rep
	}

	if n > 9999 {
		return num
	}
	return n
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	var buttons [9]button

	numButtons := 0
	for i := 0; i < len(input); i++ {
		// each button is in [] brackets
		// [9] [*9] [/2] [1->9] [oct] [bksp]

		var btn button
		if input[i] == '[' {
			i++
			digit := input[i] - '0'
			if digit <= 9 {
				// must be [9] or [1->9]
				btn.num = digit
				if input[i+1] == '-' {
					btn.op = opReplace
					btn.replacement = input[i+3] - '0'
					i += 3
				}
				i += 2
			} else {
				// not a digit, check the op
				switch input[i] {
				case '*':
					btn.op = opMul
					btn.num = input[i+1] - '0'
					i += 3
				case '/':
					btn.op = opDiv
					btn.num = input[i+1] - '0'
					i += 3
				case 'o':
					btn.op = opOct
					i += 4
				case 'b':
					btn.op = opBksp
					i += 5
				}
			}

			buttons[numButtons] = btn
			numButtons++
		}
	}

	if advent.Viz.Enabled {
		for _, btn := range buttons[:numButtons] {
			fmt.Printf("%s ", btn.String())
		}
		fmt.Println()
	}

	// find all the unique numbers we can generate from pressing 1 to 3 of
	// these buttons.
	var p1Nums [1000]byte

	for _, btn := range buttons[:numButtons] {
		// for unique
		if btn.op == opNone || (btn.op == opReplace && btn.num == 0) {
			numbersFromSeed(btn, buttons[:numButtons], &p1Nums)
		}
	}

	for i, n := range p1Nums {
		if n == 0 {
			continue
		}
		s1 += i
	}

	s2 = numbersFromDisplay(0, buttons[:numButtons])

	return s1, s2, nil
}

func numbersFromSeed(seed button, buttons []button, nums *[1000]byte) {

	num := seed.press(0)
	nums[num]++
	if advent.Viz.Enabled {
		fmt.Printf("[%s] -> %d\n", seed.String(), seed.press(0))
	}

	for _, b := range buttons {
		// press a button
		num1 := b.press(num)
		nums[num1]++
		if advent.Viz.Enabled {
			fmt.Printf("[%d]%s -> %d\n", seed, b.String(), num1)
		}
		for _, b2 := range buttons {
			// press the next one
			num2 := b2.press(num1)
			nums[num2]++

			if advent.Viz.Enabled {
				fmt.Printf("[%d]%s%s -> %d\n", seed, b.String(), b2.String(), num2)
			}
		}
	}
}

// numbersFromDisplay does a BFS starting at 0 and pressing
// buttons, summing up the total unique numbers
func numbersFromDisplay(start int, buttons []button) int {
	queue := []int{start}
	visited := make(map[int]bool)
	visited[start] = true

	total := 0

	for len(queue) > 0 {
		// Dequeue the front element
		current := queue[0]
		queue = queue[1:]

		// add this queue value to our total
		total += current

		// Enqueue unvisited neighbors
		for _, btn := range buttons {
			neighbor := btn.press(current)
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return total
}

func toOctal(n int) int {
	octal := 0
	place := 1

	for n != 0 {
		octal += (n % 8) * place
		n /= 8
		place *= 10
	}

	return octal
}
