package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func SolveA(input string) int {
	scanner := bufio.NewScanner(strings.NewReader(input))
	tot := 0
	for scanner.Scan() {
		riga := scanner.Text()
		var n int
		fmt.Sscanf(riga, "%d", &n)
		tot += n
	}
	return tot
}

func SolveB(input string) int {
	scanner := bufio.NewScanner(strings.NewReader(input))
	tot := 0
	visited := make(map[int]bool)
	nums := []int{}
	for scanner.Scan() {
		riga := scanner.Text()
		var n int
		fmt.Sscanf(riga, "%d", &n)
		nums = append(nums, n)
	}
	for {
		for _, n := range nums {
			tot += n
			if visited[tot] {
				return tot
			}
			visited[tot] = true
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
