package main

import "testing"

func TestSolveA(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"#...#\n.....\n.....\n.....\n#...#", 1},
		{".#..#\n.....\n.....\n.#..#\n.....", 1},
		{".....\n.....\n.##..\n.##..\n.....", 1},
		{"#.###\n.##.#\n##.##\n.#.#.\n.##.#", 1},
		{"#..#\n.##.\n.##.\n#..#", 2},
		{"#...#\n.....\n..#.#\n.....\n#.#.#", 2},
		{"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#", 2},
		{".##..\n.##.#\n.....\n#.##.\n..##.", 2},
		{"#.#.#\n.....\n#.#.#\n.....\n#.#.#", 5},
		{"#####\n#####\n#####\n#####\n#####", 30},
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
		{"#...#\n.....\n.....\n.....\n#...#", 1},
		{".#...\n....#\n.....\n#....\n...#.", 1},
		{"..#..\n.....\n#...#\n.....\n..#..", 1},
		{"....#..\n.......\n#......\n.......\n......#\n.......\n..#....", 1},
		{"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#", 6},
		{"..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..", 6},
		{"#.###\n.##.#\n##.##\n.#.#.\n.##.#", 5},
		{"#######\n#######\n#######\n#######\n#######\n#######\n#######", 196},
	}

	for _, tt := range tests {
		result := SolveB(tt.input)
		if result != tt.expected {
			t.Errorf("SolveB(%q) = %d, want %d", tt.input, result, tt.expected)
		}
	}
}
