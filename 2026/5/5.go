package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func SolveA(input string) int {
	panic("SolveA non implementata")
}

func SolveB(input string) int {
	panic("SolveB non implementata")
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
