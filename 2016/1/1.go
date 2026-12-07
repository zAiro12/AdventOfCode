package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

type Point struct {
	x int
	y int
}

func SolveA(input string) int {
	directions := map[int]Point{
		0: {0, 1},  // north
		1: {1, 0},  // east
		2: {0, -1}, // south
		3: {-1, 0}, // west
	}
	split := strings.Split(input, ", ")
	cursor := Point{0, 0}
	direction := 0 // start facing north

	for _, s := range split {
		turn := s[0]
		steps := 0
		fmt.Sscanf(s[1:], "%d", &steps)
		if turn == 'R' {
			direction = (direction + 1) % 4
		} else if turn == 'L' {
			direction = (direction + 3) % 4
		}
		cursor.x += directions[direction].x * steps
		cursor.y += directions[direction].y * steps
	}

	return abs(cursor.x) + abs(cursor.y)
}
func abs(x int) int {
	return int(math.Abs(float64(x)))
}

func SolveB(input string) int {
	directions := map[int]Point{
		0: {0, 1},  // north
		1: {1, 0},  // east
		2: {0, -1}, // south
		3: {-1, 0}, // west
	}
	split := strings.Split(input, ", ")
	cursor := Point{0, 0}
	direction := 0 // start facing north
	visited := make(map[Point]bool)
	visited[cursor] = true

	for _, s := range split {
		turn := s[0]
		steps := 0
		fmt.Sscanf(s[1:], "%d", &steps)
		if turn == 'R' {
			direction = (direction + 1) % 4
		} else if turn == 'L' {
			direction = (direction + 3) % 4
		}
		for i := 0; i < steps; i++ {
			cursor.x += directions[direction].x
			cursor.y += directions[direction].y
			// Check if this point has been visited before
			if visited[cursor] {
				return abs(cursor.x) + abs(cursor.y)
			}
			visited[cursor] = true
		}
	}

	return -1
}

func main() {
	filename := "1.txt"
	if len(os.Args) > 1 {
		filename = "test.txt"
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	fmt.Println("SolveA:", SolveA(string(data)))
	fmt.Println("SolveB:", SolveB(string(data)))
}
