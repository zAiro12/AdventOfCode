package main

import "testing"

func TestCalcPunteggio(t *testing.T) {
	tests := []struct {
		name     string
		board    Board
		expected int
	}{
		{"angolo in alto a sinistra", Board{board: map[Point]rune{{0, 0}: 'J'}}, 13},
		{"angolo in basso a destra", Board{board: map[Point]rune{{2, 25}: 'J'}}, 26338},
		{"ostruzioni e tracce sconosciute", Board{board: map[Point]rune{{2, 25}: '#', {1, 25}: '.'}}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := tt.board.calcPunteggio(); result != tt.expected {
				t.Errorf("calcPunteggio(%v) = %d, want %d", tt.board, result, tt.expected)
			}
		})
	}
}

func TestSolveA(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			"esempio 1",
			"...#..\n......\nF...F.\nL..7..\n......\n...#..",
			290521,
		},
		{
			"mainboard piccola",
			"F-7\n|#|\nL-J",
			50104,
		},
		{
			"mainboard grande",
			"..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n.....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........",
			1853455,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SolveA(tt.input)
			if result != tt.expected {
				t.Errorf("SolveA(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestSolveB(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			"esempio 1",
			"...#..\n......\nF...F.\nL..7..\n......\n...#..",
			662985,
		},
		{
			"esempio 1 parzialmente riparato",
			"F-7#F7\nL.....\nF..JF.\nL..7..\nF.....\nL-J#LJ",
			662985,
		},
		{
			"mainboard grande",
			"..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n.....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........",
			2663193,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SolveB(tt.input)
			if result != tt.expected {
				t.Errorf("SolveB(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}
