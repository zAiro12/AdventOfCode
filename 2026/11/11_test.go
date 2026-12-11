package main

import (
	"os"
	"testing"
)

func TestSolveA(t *testing.T) {
	data, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"esempio", string(data), 3545},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SolveA(tt.input); got != tt.want {
				t.Errorf("SolveA(%q) = %d, atteso %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestSolveB(t *testing.T) {
	data, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"esempio", string(data), 40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SolveB(tt.input); got != tt.want {
				t.Errorf("SolveB(%q) = %d, atteso %d", tt.input, got, tt.want)
			}
		})
	}
}
