package advent_test

import (
	"slices"
	"sort"
	"testing"

	"github.com/sirgwain/advent-of-code/advent"
)

func TestHeapPermute(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		input string
		count int      // expected number of permutations (n!)
		want  []string // expected permutations (sorted); nil to only check count/uniqueness
	}{
		{name: "a", input: "a", count: 1, want: []string{"a"}},
		{name: "ab", input: "ab", count: 2, want: []string{"ab", "ba"}},
		{name: "abc", input: "abc", count: 6, want: []string{"abc", "acb", "bac", "bca", "cab", "cba"}},
		{name: "abcd", input: "abcd", count: 24},
		{name: "abcdef", input: "abcdef", count: 720},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slice := []byte(tt.input)
			var got []string
			advent.HeapPermute(slice, len(slice), func(perm []byte) {
				// perm is the same backing slice mutated in place, so copy it
				got = append(got, string(perm))
			})

			if len(got) != tt.count {
				t.Fatalf("got %d permutations, want %d", len(got), tt.count)
			}

			// every permutation should be unique
			seen := make(map[string]bool, len(got))
			for _, p := range got {
				if seen[p] {
					t.Errorf("duplicate permutation %q", p)
				}
				seen[p] = true
			}

			// every permutation should contain exactly the input's characters
			sortedInput := []byte(tt.input)
			slices.Sort(sortedInput)
			for _, p := range got {
				b := []byte(p)
				slices.Sort(b)
				if string(b) != string(sortedInput) {
					t.Errorf("permutation %q is not a rearrangement of %q", p, tt.input)
				}
			}

			if tt.want != nil {
				sort.Strings(got)
				if !slices.Equal(got, tt.want) {
					t.Errorf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}
