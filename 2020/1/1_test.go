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
	input := readTestInput(t)
	want := 514579
	t.Skip("rimuovere lo skip quando SolveA è implementata")

	if got := SolveA(input); got != want {
		t.Errorf("SolveA() = %d, want %d", got, want)
	}
}

func TestSolveB(t *testing.T) {
	input := readTestInput(t)
	want := 241861950
	t.Skip("rimuovere lo skip quando SolveB è implementata")

	if got := SolveB(input); got != want {
		t.Errorf("SolveB() = %d, want %d", got, want)
	}
}
