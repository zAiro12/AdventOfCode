package main

import "testing"

const regione1 = `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`

const regione2 = `#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`

const regione3 = `#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`

func TestSolveA(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"prima regione", regione1, 28},
		{"seconda regione", regione2, 36},
		{"terza regione", regione3, 48},
		{"tutte le regioni", regione1 + "\n\n" + regione2 + "\n\n" + regione3, 48384},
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
		{"prima regione", regione1, 21},
		{"seconda regione", regione2, 16},
		{"terza regione", regione3, 34},
		{"tutte le regioni", regione1 + "\n\n" + regione2 + "\n\n" + regione3, 11424},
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
