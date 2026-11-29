package day19

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/sirgwain/advent-of-code/advent"
)

type Day struct {
}

type tokenIndex = int8
type tokenKey = uint16

func (d *Day) Run(input []byte) (int, int, error) {
	var s1, s2 int

	rulesBytes, medicineMolecule, _ := bytes.Cut(bytes.TrimSpace(input), []byte("\n\n"))

	// a list of all tokens like
	// 0 = e
	// 1 = Al
	// 2 = Ar
	var tokens [32]tokenKey
	tokenCount := int8(0)

	type token struct {
		index tokenIndex
		key   tokenKey
	}

	type rule struct {
		token        tokenIndex   // index of this token
		key          tokenKey     // packed token key
		replacements []tokenIndex // indices of the tokens to replace this with
	}

	var lookup [1024]tokenIndex // lookup table of token keys to token indicies
	for i := range lookup {
		lookup[i] = -1
	}

	// formats are an uppercase followed by lowercase, or a single uppercase/lowercase letter
	// Al => ThF
	// B => BCa
	// e => HF
	ruleCount := byte(0)
	var rules [64]rule
	maxReplacements := 0
	for line := range bytes.Lines(rulesBytes) {
		line = bytes.TrimSpace(line)

		lineTokens := tokenize(line)

		// for each of these tokens, store it in the tokens list by index
		for _, t := range lineTokens {
			tokenIndex := lookup[t]
			if tokenIndex == -1 {
				lookup[t] = tokenCount
				tokenIndex = tokenCount
				tokens[tokenIndex] = t
				tokenCount++
			}
		}

		// create a new rule
		r := rule{
			token: lookup[lineTokens[0]], // the first line token is the key
			key:   lineTokens[0],
		}
		for _, t := range lineTokens[1:] {
			r.replacements = append(r.replacements, lookup[t])
		}

		// record maxReplacements so later permutations can create a new target big enough for a large replacement
		maxReplacements = max(maxReplacements, len(lineTokens[1:]))

		rules[ruleCount] = r
		ruleCount++
	}

	medicineMolecule = bytes.TrimSpace(medicineMolecule)
	targetKeys := tokenize(bytes.TrimSpace(medicineMolecule))
	var target []tokenIndex

	// record all the tokens from the target
	for _, t := range targetKeys {
		tokenIndex := lookup[t]
		if tokenIndex == -1 {
			lookup[t] = tokenCount
			tokenIndex = tokenCount
			tokens[tokenIndex] = t
			tokenCount++
		}
		target = append(target, tokenIndex)
	}

	// part 1, generate permutations
	perms := make(map[string]bool)
	targetReplaced := make([]tokenIndex, len(target), len(target)+maxReplacements)

	for i, ti := range target {
		for j := range ruleCount {
			rule := rules[j]
			if rule.token != ti {
				continue
			}

			copy(targetReplaced, target)
			targetReplaced = append(targetReplaced[:i], rule.replacements...)
			targetReplaced = append(targetReplaced, target[i+1:]...)
			perms[fmt.Sprintf("%v", targetReplaced)] = true
		}
	}

	s1 = len(perms)
	s2 = part2(medicineMolecule)

	if advent.Viz.Enabled {
		fmt.Printf("Summary: \ntokens: %d\n\n", tokenCount)
		for i := range tokenCount {
			fmt.Printf("%d = %s\n", i, unpackLetters(tokens[i]))
		}

		fmt.Println("rules:")
		for i := range ruleCount {
			fmt.Printf("%s => ", unpackLetters(uint16(rules[i].key)))
			for _, rep := range rules[i].replacements {
				fmt.Printf("%s", unpackLetters(tokens[rep]))
			}
			fmt.Println()
		}

		fmt.Println("string")
		fmt.Println(string(medicineMolecule))
		fmt.Printf("%v\n", target)

		fmt.Println("permutations")
		for k := range perms {
			fmt.Println(k)
		}
	}

	return s1, s2, nil
}

// well dang, this is apparently just a "look at the input" day
// and I couldn't wrap my head around a cyk solution
// https://www.reddit.com/r/adventofcode/comments/3xflz8/comment/cy4etju/
func part2(molecule []byte) int {
	tokens := 0

	for _, c := range molecule {
		if c >= 'A' && c <= 'Z' {
			tokens++
		}
	}

	return tokens -
		bytes.Count(molecule, []byte("Rn")) -
		bytes.Count(molecule, []byte("Ar")) -
		2*bytes.Count(molecule, []byte("Y")) - 1
}

// encode encodes a set of input bytes with these rules
// Ab => packed 10 bit uint16 with upper and lowercase letter
// A => packed 10 bit uint16 with uppercase letter
// a => packed 10 bit uint16 with lowercase letter
//
// an uppercase followed by an uppercase starts a new token
func tokenize(input []byte) []uint16 {
	var encoded []uint16
	for i := 0; i < len(input); i++ {
		if !advent.IsLetter(input[i]) {
			continue
		}
		cur := input[i]
		if advent.Lowercase(cur) {
			// single lowercase key
			encoded = append(encoded, packLetters(0, cur))
			continue
		}

		// check for Aa or AB
		var next byte
		if i != len(input)-1 && advent.IsLetter(input[i+1]) {
			next = input[i+1]
		}

		if advent.Uppercase(next) {
			// next is uppercase, encode just the current
			encoded = append(encoded, packLetters(cur, 0))
			continue
		}

		// Ab style encoding
		encoded = append(encoded, packLetters(cur, next))
		i++ // skip next
	}
	return encoded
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
