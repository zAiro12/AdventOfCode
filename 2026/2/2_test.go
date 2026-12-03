package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		result := SolveA(tt.input)
		if result != tt.expected {
			t.Errorf("SolveA(%q) = %d, want %d", tt.input, result, tt.expected)
		}
	}
}

func TestSolveB(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
		{"", 0},
		{"r", 6},
		{"o", 1},
		{"or", 7},
		{"vvvvvv\n", 35},
	}

	for _, tt := range tests {
		result := SolveB(tt.input)
		if result != tt.expected {
			t.Errorf("SolveB(%q) = %d, want %d", tt.input, result, tt.expected)
		}
	}

}

func TestSolveBInvalidInstruction(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("SolveB should reject invalid instructions")
		}
	}()
	SolveB("rx")
}
