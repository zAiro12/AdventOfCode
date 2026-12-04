package main

import "testing"

func TestSolveA(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`
	want := 16

	if got := SolveA(input); got != want {
		t.Errorf("SolveA(%q) = %d, want %d", input, got, want)
	}
}

func TestSolveB(t *testing.T) {
	t.Skip("sostituire input e risultato atteso")
}
