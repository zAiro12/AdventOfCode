package main

import "testing"

func TestSolveA(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 4268},
		{"[9] [*9] [/2] [1->9] [oct] [bksp]\n", 4268},
	}

	for _, tt := range tests {
		result := SolveA(tt.input)
		if result != tt.expected {
			t.Errorf("SolveA(%q) = %d, want %d", tt.input, result, tt.expected)
		}
	}
}
