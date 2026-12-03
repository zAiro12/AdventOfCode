package main

import (
	"fmt"
	"os"
	"strings"
)

func SolveA(input string) int {
	// Map dei colori alle loro posizioni nel ciclo: r, o, y, g, b, v
	colorMap := map[rune]int{
		'r': 0, // red
		'o': 1, // orange
		'y': 2, // yellow
		'g': 3, // green
		'b': 4, // blue
		'v': 5, // violet
	}

	totalDistance := 0
	currentPosition := 0 // Robot parte da red (posizione 0)

	for _, instruction := range input {
		targetColor := colorMap[instruction]

		// Trova la prossima posizione del colore desiderato
		// Il ciclo si ripete ogni 6 posizioni (r, o, y, g, b, v)
		nextPosition := currentPosition + 1
		for {
			if nextPosition%6 == targetColor {
				break
			}
			nextPosition++
		}

		// Distanza percorsa
		distance := nextPosition - currentPosition
		totalDistance += distance

		// Aggiorna la posizione del robot
		currentPosition = nextPosition
	}

	return totalDistance
}

func SolveB(input string) int {
	const colors = "roygbv"
	var remaining [6]int

	for _, instruction := range strings.TrimSpace(input) {
		color := strings.IndexRune(colors, instruction)
		if color < 0 {
			panic(fmt.Sprintf("istruzione non valida: %q", instruction))
		}
		remaining[color]++
	}

	position, totalDistance := 0, 0
	for {
		moved := false
		for distance := len(colors); distance > 0; distance-- {
			next := (position + distance) % len(colors)
			if remaining[next] > 0 {
				remaining[next]--
				position = next
				totalDistance += distance
				moved = true
				break
			}
		}
		if !moved {
			return totalDistance
		}
	}
}

func main() {
	filename := "2.txt"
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
