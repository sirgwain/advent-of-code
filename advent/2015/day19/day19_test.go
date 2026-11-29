package day19

import "testing"

func Test_packLetters(t *testing.T) {
	tests := []struct {
		name  string
		upper byte
		lower byte
		want  uint16
	}{
		{name: "A", upper: 'A', lower: 0, want: ('A' & 31) << 5},
		{name: "a", upper: 0, lower: 'a', want: ('a' & 31)},
		{name: "Aa", upper: 'A', lower: 'a', want: ('A'&31)<<5 | ('a' & 31)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := packLetters(tt.upper, tt.lower)

			if got != tt.want {
				t.Errorf("packLetters() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_unpackLetters(t *testing.T) {
	tests := []struct {
		name string
		key  uint16
		want string
	}{
		{name: "Aa", key: packLetters('A', 'a'), want: "Aa"},
		{name: "a", key: packLetters(0, 'a'), want: "a"},
		{name: "A", key: packLetters('A', 0), want: "A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unpackLetters(tt.key)
			if got != tt.want {
				t.Errorf("unpackLetters() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_replace(t *testing.T) {
	tests := []struct {
		name        string
		input       []byte
		index       int
		size        int
		replacement []byte
		want        string
	}{
		{name: "HOH H => HO", input: []byte("HOH"), index: 0, size: 1, replacement: []byte("HO"), want: "HOOH"},
		{name: "HOH H => HO 2", input: []byte("HOH"), index: 2, size: 1, replacement: []byte("HO"), want: "HOHO"},
		{name: "HOH H => OH", input: []byte("HOH"), index: 0, size: 1, replacement: []byte("OH"), want: "OHOH"},
		{name: "HOH H => OH 2", input: []byte("HOH"), index: 2, size: 1, replacement: []byte("OH"), want: "HOOH"},
		{name: "HOH O => HH", input: []byte("HOH"), index: 1, size: 1, replacement: []byte("HH"), want: "HHHH"},
		{name: "AbA Ab => Ca", input: []byte("AbA"), index: 0, size: 2, replacement: []byte("Ca"), want: "CaA"},
		{name: "AbAbA Ab => Ca", input: []byte("AbAbA"), index: 2, size: 2, replacement: []byte("Ca"), want: "AbCaA"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := replace(tt.input, tt.index, tt.size, tt.replacement)

			if got != tt.want {
				t.Errorf("replace() = %v, want %v", got, tt.want)
			}
		})
	}
}
