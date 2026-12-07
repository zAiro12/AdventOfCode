package main

import (
	"os"
	"testing"
)

func readTestInput(t *testing.T) string {
	t.Helper()

	input, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(input)
}

func TestSolveA(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "main example", input: readTestInput(t), want: 3},
		{name: "positive changes", input: "+1\n+1\n+1", want: 3},
		{name: "returns to zero", input: "+1\n+1\n-2", want: 0},
		{name: "negative changes", input: "-1\n-2\n-3", want: -6},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SolveA(test.input); got != test.want {
				t.Errorf("SolveA() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestSolveB(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "main example", input: readTestInput(t), want: 2},
		{name: "returns to zero", input: "+1\n-1", want: 0},
		{name: "repeats at ten", input: "+3\n+3\n+4\n-2\n-4", want: 10},
		{name: "repeats at five", input: "-6\n+3\n+8\n+5\n-6", want: 5},
		{name: "repeats at fourteen", input: "+7\n+7\n-2\n-7\n-4", want: 14},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SolveB(test.input); got != test.want {
				t.Errorf("SolveB() = %d, want %d", got, test.want)
			}
		})
	}
}
