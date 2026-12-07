package main

import "testing"

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestSolveA(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  point
	}{
		{
			name:  "esempio",
			input: example,
			want:  point{x: 10185, y: 13797},
		},
		{
			name:  "ignora istruzioni non collegate",
			input: example + "\nX is +0,+0 from Y\nY is +0,+0 from X",
			want:  point{x: 10185, y: 13797},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SolveA(tt.input, false, "SHOVEL"); got != tt.want {
				t.Errorf("SolveA() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolveB(t *testing.T) {
	input := `A is at 10,20
B is +8,-6 from A
X is between A and B`
	want := point{x: 14, y: 17}

	if got := SolveB(input, "X"); got != want {
		t.Errorf("SolveB() = %v, want %v", got, want)
	}
}

func TestSolveBBacksolvesOffset(t *testing.T) {
	input := `A is +8,-6 from X
A is at 10,20`
	want := point{x: 2, y: 26}

	if got := SolveB(input, "X"); got != want {
		t.Errorf("SolveB() = %v, want %v", got, want)
	}
}

func TestResolvePointSolvesInterdependentMidpoints(t *testing.T) {
	input := `A is at 0,0
B is at 0,0
C is at 7,0
P is between A and Q
Q is between B and R
R is between C and P
X is +0,+0 from P`
	positions, fromRules, betweenRules := leggiInput(input)

	got, ok := resolvePoint("X", positions, fromRules, betweenRules)
	if !ok {
		t.Fatal("resolvePoint() could not resolve X from the interdependent midpoint rules")
	}
	want := point{x: 1, y: 0}
	if got != want {
		t.Errorf("resolvePoint() = %v, want %v", got, want)
	}
}

func TestResolvePointDoesNotGuessUnderdeterminedPosition(t *testing.T) {
	input := `X is +0,+0 from Y`
	positions, fromRules, betweenRules := leggiInput(input)

	if _, ok := resolvePoint("X", positions, fromRules, betweenRules); ok {
		t.Fatal("resolvePoint() reported a position without an absolute coordinate constraint")
	}
}
