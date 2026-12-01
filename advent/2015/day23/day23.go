package day23

import (
	"bytes"
	"fmt"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

type op byte

const (
	opJmp op = iota
	opJie
	opJio
	opHlf
	opTpl
	opInc
)

type operand byte

const (
	opReg operand = iota
	opImm
)

type reg byte

const (
	regA = iota
	regB
)

func (r reg) String() string {
	switch r {
	case regA:
		return "a"
	case regB:
		return "b"
	}
	return "?"
}

type inst struct {
	op       op         // the operator of the instruction
	reg      reg        // the register this instruction operates on
	operands [2]operand // the one or two operands for the instruction
	disp     int16      // the displacement for jmp immediates
}

func (i inst) String() string {
	switch i.op {
	case opJmp:
		return fmt.Sprintf("jmp %d", i.disp)
	case opJie:
		return fmt.Sprintf("jie %s, %d", i.reg, i.disp)
	case opJio:
		return fmt.Sprintf("jio %s, %d", i.reg, i.disp)
	case opHlf:
		return fmt.Sprintf("hlf %s", i.reg)
	case opTpl:
		return fmt.Sprintf("tpl %s", i.reg)
	case opInc:
		return fmt.Sprintf("inc %s", i.reg)
	}
	return "unknown"
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	// input like
	// jio a, +16
	// inc a
	input = bytes.TrimSpace(input)
	var instructions [64]inst

	count := 0
	for line := range bytes.Lines(bytes.TrimSpace(input)) {
		var i inst
		m := string(line[:3])
		sign := int16(1)
		switch m {
		case "jmp":
			// jmps have a displacement offset
			// from the current instruction
			// jmp +10
			// jmp -7
			i.op = opJmp
			if line[4] == '-' {
				sign = -1
			}
			disp, _ := advent.Atoi(line[5:])
			i.operands[1] = opImm
			i.disp = int16(disp) * sign

		case "jie":
			// jie a, +4
			i.op = opJie
			// reg operand
			i.operands[0] = opReg
			i.reg = reg(line[4] - 'a')

			// imm operand
			if line[7] == '-' {
				sign = -1
			}
			disp, _ := advent.Atoi(line[8:])
			i.operands[1] = opImm
			i.disp = int16(disp) * sign

		case "jio":
			// jio a, +8
			i.op = opJio
			// reg operand
			i.operands[0] = opReg
			i.reg = reg(line[4] - 'a')

			// imm operand
			if line[7] == '-' {
				sign = -1
			}
			disp, _ := advent.Atoi(line[8:])
			i.operands[1] = opImm
			i.disp = int16(disp) * sign
		case "hlf":
			// hlf a
			i.op = opHlf

			// reg operand
			i.operands[0] = opReg
			i.reg = reg(line[4] - 'a')

		case "tpl":
			// tpl a
			i.op = opTpl

			// reg operand
			i.operands[0] = opReg
			i.reg = reg(line[4] - 'a')
		case "inc":
			// inc a
			i.op = opInc

			// reg operand
			i.operands[0] = opReg
			i.reg = reg(line[4] - 'a')
		}
		instructions[count] = i
		count++
	}

	// two regs, a and b, start at 0
	var registers [2]uint

	s1 = int(runProgram(instructions, count, registers)[1])
	// part 2, set register a to 1
	registers[0] = 1
	registers[1] = 0
	s2 = int(runProgram(instructions, count, registers)[1])

	return s1, s2, nil
}

func runProgram(instructions [64]inst, count int, registers [2]uint) [2]uint {
instructionloop:
	for i := 0; i < count; {
		inst := instructions[i]
		if advent.Viz.Enabled {
			fmt.Printf("0x%02x: %s [a: %d, b: %d]\n", i, inst, registers[0], registers[1])
		}
		switch inst.op {
		case opJmp:
			i += int(inst.disp)
		case opJie:
			if registers[inst.reg]%2 == 0 {
				i += int(inst.disp)
			} else {
				i++
			}
		case opJio:
			if registers[inst.reg] == 1 {
				i += int(inst.disp)
			} else {
				i++
			}
		case opHlf:
			registers[inst.reg] >>= 1
			i++
		case opTpl:
			registers[inst.reg] *= 3
			i++
		case opInc:
			registers[inst.reg]++
			i++
		default:
			if advent.Viz.Enabled {
				fmt.Printf("0x%02x: unknown instruction, done", i)
			}
			break instructionloop
		}
	}

	return registers

}
