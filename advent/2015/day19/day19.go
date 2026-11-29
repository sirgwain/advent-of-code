package day19

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

type mapping struct {
	source []byte
	dest   []byte
}

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	mappingBytes, medicineMolecule, _ := bytes.Cut(bytes.TrimSpace(input), []byte("\n\n"))

	// formats are an uppercase followed by lowercase, or a single uppercase/lowercase letter
	// Al => ThF
	// B => BCa
	// e => HF

	// lookup table based on the packed letter key, contains the index to the replacments
	var lookup [1024][]byte
	var replacements [64][]byte

	i := byte(0)
	for line := range bytes.Lines(mappingBytes) {
		line = bytes.TrimSpace(line)
		var replacement []byte
		upper := line[0]
		lower := line[1]
		if lower == ' ' {
			if advent.Uppercase(upper) {
				// first letter is uppercase
				lower = 0
				replacement = line[len("B => "):]
			} else {
				// first letter is uppercase
				lower = upper
				upper = 0
				replacement = line[len("A => "):]
			}
		} else {
			// 2 letters 'Ab => '
			replacement = line[len("Ab => "):]
		}
		key := packLetters(upper, lower)
		lookup[key] = append(lookup[key], i)
		replacements[i] = replacement
		i++
	}

	medicineMolecule = bytes.TrimSpace(medicineMolecule)

	// part 1, generate permutations
	perms := make(map[string]bool)

	for i := 0; i < len(medicineMolecule); i++ {
		cur := medicineMolecule[i]
		var next byte
		if i != len(medicineMolecule)-1 {
			next = medicineMolecule[i+1]
		}

		// we check either A, a, or Aa
		var keys [2]uint16
		if advent.Uppercase(cur) {
			keys[0] = packLetters(cur, 0)
			if advent.Lowercase(next) {
				keys[1] = packLetters(cur, next)
			}
		} else {
			// cur is lowercase
			keys[1] = packLetters(0, cur)
		}

		for _, key := range keys {
			if key == 0 {
				continue
			}

			for _, repIndex := range lookup[key] {
				size := 1
				if key&0b11111_00000 > 0 && key&0b00000_11111 > 0 {
					size = 2
				}
				out := replace(medicineMolecule, i, size, replacements[repIndex])
				perms[out] = true
			}
		}
	}

	s1 = len(perms)

	// part 2, build a molecule
	// works on test input, takes too long on real input...
	// s2 = buildMolecule(string(medicineMolecule), lookup, replacements)

	if advent.Viz.Enabled {
		for key, repIndexes := range lookup {
			if key == 0 {
				continue
			}
			for _, i := range repIndexes {
				fmt.Printf("%s => %s\n", unpackLetters(uint16(key)), replacements[i])
			}
		}

		fmt.Println("string")
		fmt.Println(string(medicineMolecule))

		fmt.Println("permutations")
		for k := range perms {
			fmt.Println(k)
		}
	}

	return s1, s2, nil
}

// buildMolecule finds the minimum steps to build a target molecule
// do a BFS to find the molecule
func buildMolecule(target string, lookup [1024][]byte, replacements [64][]byte) int {
	// build from the starter molecule e to the target

	type state struct {
		node string
		dist int
	}

	queue := []state{{node: "e", dist: 0}}

	for head := 0; head < len(queue); head++ {
		curNode := queue[head]

		if advent.Viz.Enabled {
			fmt.Printf("%s dist: %d\n", curNode.node, curNode.dist)
		}

		if curNode.node == target {
			return curNode.dist
		}

		// replace in the node
		molecule := []byte(curNode.node)
		for i := 0; i < len(molecule); i++ {
			cur := molecule[i]
			var next byte
			if i != len(molecule)-1 {
				next = molecule[i+1]
			}

			// we check either A, a, or Aa
			var keys [2]uint16
			if advent.Uppercase(cur) {
				keys[0] = packLetters(cur, 0)
				if advent.Lowercase(next) {
					keys[1] = packLetters(cur, next)
				}
			} else {
				// cur is lowercase
				keys[1] = packLetters(0, cur)
			}

			for _, key := range keys {
				if key == 0 {
					continue
				}

				for _, repIndex := range lookup[key] {
					size := 1
					if key&0b11111_00000 > 0 && key&0b00000_11111 > 0 {
						size = 2
					}
					out := replace(molecule, i, size, replacements[repIndex])
					queue = append(queue, state{node: out, dist: curNode.dist + 1})
				}
			}
		}

	}

	return -1
}

// replace replaces bytes at an index with a replacement and a size of the source
// to be replaced.
func replace(input []byte, index, size int, replacement []byte) string {
	var sb strings.Builder
	sb.Grow(len(input) - size + len(replacement))
	sb.Write(input[:index])
	sb.Write(replacement)
	sb.Write(input[index+size:])
	return sb.String()
}

// packLetters packs an uppercase and lowercase letter into a single 10 bit
// number. Use 0 for upper if it is not present
func packLetters(upper, lower byte) uint16 {
	return uint16(upper&31)<<5 | uint16(lower&31)
}

// unpackLetters takes a key and converts it back into a string of bytes
func unpackLetters(key uint16) string {
	upper, lower := byte(key>>5), byte(key&31)
	if upper != 0 && lower != 0 {
		return string([]byte{upper + 'A' - 1, lower + 'a' - 1})
	} else if upper != 0 {
		return string([]byte{upper + 'A' - 1})
	}
	return string([]byte{lower + 'a' - 1})
}
