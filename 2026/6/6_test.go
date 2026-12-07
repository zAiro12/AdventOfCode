package main

import "testing"

func TestSolveA(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "esempio",
			input: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			expected: 6,
		},
		{
			name: "esempio con collegamenti invertiti",
			input: `8-7,6,3
9-6
4-1,9
6-1,5
7-5
2-5,9
1-3
`,
			expected: 6,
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
		name  string
		input string
		want  coordinates
	}{
		{
			name: "esempio",
			input: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			want: coordinates{x: 12, y: 22},
		},
		{
			name: "esempio_con_collegamenti_invertiti",
			input: `8-7
9-6
8-6
4-1
6-1
7-5
6-5
2-5
2-9
4-9
1-3
3-8`,
			want: coordinates{x: 12, y: 22},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SolveB(tc.input, true)
			if got != tc.want {
				t.Fatalf("SolveB() = %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("luce destinazione assente", func(t *testing.T) {
		defer func() {
			if got := recover(); got != "luce 2026 non trovata nella griglia ricostruita" {
				t.Errorf("panic = %v, want errore per luce 2026 assente", got)
			}
		}()
		SolveB(tests[0].input, false)
	})
}