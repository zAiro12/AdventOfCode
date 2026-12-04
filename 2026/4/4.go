package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func minInstructions(barcode string) int {
	n := len(barcode)

	for k := 1; k <= n; k++ {
		valid := true
		instructions := make([]byte, k)

		for i := 0; i < k; i++ {
			instructions[i] = '?'
		}

		for i := 0; i < n; i++ {
			pos := i % k
			color := barcode[i]

			if color == '?' {
				continue
			}

			if instructions[pos] == '?' {
				instructions[pos] = color
			} else if instructions[pos] != color {
				valid = false
				break
			}
		}

		if valid {
			return k
		}
	}

	return n
}

func SolveA(input string) int {
	scanner := bufio.NewScanner(strings.NewReader(input))

	tot := 0
	for scanner.Scan() {
		riga := scanner.Text()
		tot += minInstructions(riga)
	}

	return tot
}

func SolveB(input string) int {
	lines := strings.Join(strings.Fields(input), "")
	return minInstructions(lines)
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
