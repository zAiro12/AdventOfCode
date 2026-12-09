package main

import "testing"

const example = `Seed: abcde
Password start: 60
Password length: 8`

func TestSolveA(t *testing.T) {
	want := "dceacbed"

	if got := SolveA(example); got != want {
		t.Errorf("SolveA() = %q, want %q", got, want)
	}
}

func TestSolveB(t *testing.T) {
	want := "edebcaac"

	if got := SolveB(example); got != want {
		t.Errorf("SolveB() = %q, want %q", got, want)
	}
}
