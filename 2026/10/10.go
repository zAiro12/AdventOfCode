package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Point struct {
	x, y int
}
type Board struct {
	points map[Point]rune
	start, end []Point
}

func leggiInput(input string) []Board {
	var boards []Board
	var board Board
	board.points = make(map[Point]rune)
	
	scanner := bufio.NewScanner(strings.NewReader(input))
	var x int
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			boards = append(boards, board)
			board = Board{}
			board.points = make(map[Point]rune)
			x = 0
			continue
		}
		for y, char := range line {
			switch char {
			case '@':
				board.start = append(board.start, Point{x: x, y: y})
			case 'S':
				board.end = append(board.end, Point{x: x, y: y})
			}
			board.points[Point{x: x, y: y}] = char
		}
		x++
	}
	if len(board.points) > 0 {
		boards = append(boards, board)
	}
	return boards
}

func checkPossibilita(board Board, curr Point) []Point {
	var possibili []Point
	direzioni := []Point{
		{x: -1, y: 0},
		{x: 1, y: 0},
		{x: 0, y: -1},
		{x: 0, y: 1},
	}
	for _, d := range direzioni {
		next := Point{x: curr.x + d.x, y: curr.y + d.y}
		if _, ok := board.points[next]; ok && board.points[next] != '#' {
			possibili = append(possibili, next)
		}
	}
	return possibili
}

func calcolaPercorso(board Board) int{
	var coda []Point
	visited := make(map[Point]bool)
	distanze := make(map[Point]int)
	var sumDistanze int
	for _, start := range board.start {
		coda = append(coda, start)
		distanze[start] = 0
		visited[start] = true

		for len(coda) > 0 {
			curr := coda[0]
			coda = coda[1:]
			visited[curr] = true

			toCheck := checkPossibilita(board, curr)
			for _, next := range toCheck {
				if !visited[next] && board.points[next] != '#' {
					coda = append(coda, next)
					distanze[next] = distanze[curr] + 1
					visited[next] = true
				}
			}
		}
		// Reset visited
		visited = make(map[Point]bool)
	}
	for _, end := range board.end {
		if dist, ok := distanze[end]; ok {
			sumDistanze += dist
		}
	}
	return sumDistanze
}

func calcolaPercorsiSimultanei(board Board) int{
	visited := make(map[Point]bool)
	distanze := make(map[Point]int)
	var sumDistanze int
	start := board.start
	coda := make([][]Point, len(start))
	for i, s := range start {
		coda[i] = []Point{s}
		distanze[s] = 0
		visited[s] = true
	}

	for {
		for i := range start {
			toCheck := checkPossibilita(board, curr)
			// fmt.Println(i, coda[i])
			fmt.Println(i, len(coda))
		}

		if true{
			break
		}
	}
	fmt.Println(coda)
	return sumDistanze
}

func SolveA(input string) int {
	boards := leggiInput(input)
	result := 1
	for _, board := range boards {
		result *= calcolaPercorso(board)
	}
	return result
}

func SolveB(input string) int {
	boards := leggiInput(input)
	result := 1
	for _, board := range boards {
		result *= calcolaPercorsiSimultanei(board)
	}
	return result
}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	filename := filepath.Base(dir) + ".txt"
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
