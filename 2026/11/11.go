package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var debug bool

func logf(format string, args ...any) {
	if debug {
		fmt.Printf(format, args...)
	}
}

func atoi(str1, str2 string) int {
	i, ok1 := strconv.Atoi(str1)
	if ok1 != nil {
		i = 0
	}
	j, ok2 := strconv.Atoi(str2)
	if ok2 != nil {
		j = 0
	}
	logf("    [atoi] %q err=%v -> %d | %q err=%v -> %d\n", str1, ok1, i, str2, ok2, j)
	return i + j
}

func risolvi11(line string, acc int) int {
	var addendo1, addendo2 string
	var segno, direzioneSegno rune
	var numToCompare int
	if strings.Contains(line, "if") {
		n, err := fmt.Sscanf(line, "acc = %s %c %s if acc %c %d", &addendo1, &segno, &addendo2, &direzioneSegno, &numToCompare)
		logf("  [parse if] n=%d err=%v addendo1=%q segno=%q addendo2=%q cond=%q %d\n", n, err, addendo1, segno, addendo2, direzioneSegno, numToCompare)
		if (direzioneSegno == '<' && acc < numToCompare) || (direzioneSegno == '>' && acc > numToCompare) {
			logf("  [cond] vera, eseguo\n")
			switch segno {
			case '+':
				acc += atoi(addendo1, addendo2)
			case '-':
				if addendo1 == "acc" {
					acc -= atoi(addendo1, addendo2)
				} else {
					acc = atoi(addendo1, addendo2) - acc
				}
			}
		} else {
			logf("  [cond] falsa, salto\n")
		}
	} else {
		n, err := fmt.Sscanf(line, "acc = %s %c %s", &addendo1, &segno, &addendo2)
		logf("  [parse] n=%d err=%v addendo1=%q segno=%q addendo2=%q\n", n, err, addendo1, segno, addendo2)
		switch segno {
		case '+':
			acc += atoi(addendo1, addendo2)
		case '-':
			if addendo1 == "acc" {
				acc -= atoi(addendo1, addendo2)
			} else {
				acc = atoi(addendo1, addendo2) - acc
			}

		}
	}
	logf("  [acc] -> %d\n", acc)

	return acc
}

func invertOp(afterVal int, op1 string, segno rune, op2 string) (int, bool) {
	var x int
	var err error
	if op1 == "acc" {
		x, err = strconv.Atoi(op2)
	} else {
		x, err = strconv.Atoi(op1)
	}
	if err != nil {
		return 0, false
	}

	switch segno {
	case '+':
		return afterVal - x, true
	case '-':
		if op1 == "acc" {
			// afterVal = prevVal - x  =>  prevVal = afterVal + x
			return afterVal + x, true
		}
		// afterVal = x - prevVal  =>  prevVal = x - afterVal
		return x - afterVal, true
	default:
		return 0, false
	}
}

func condMatches(val int, op rune, target int) bool {
	if op == '<' {
		return val < target
	}
	return val > target
}

func SolveA(input string) int {
	acc := 2026
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		acc = risolvi11(scanner.Text(), acc)
	}
	return acc
}

func SolveB(input string) int {
	var inputLines []string
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			inputLines = append(inputLines, line)
		}
	}

	targets := map[int]bool{2026: true}

	for i := len(inputLines) - 1; i >= 0; i-- {
		line := inputLines[i]
		nextTargets := make(map[int]bool)

		var op1, op2 string
		var segno, dirCond rune
		var numCond int
		hasCond := strings.Contains(line, "if")

		if hasCond {
			n, err := fmt.Sscanf(line, "acc = %s %c %s if acc %c %d", &op1, &segno, &op2, &dirCond, &numCond)
			if err != nil || n < 5 {
				continue
			}
			for afterVal := range targets {
				// 1. Se l'istruzione è stata eseguita
				if prevVal, ok := invertOp(afterVal, op1, segno, op2); ok {
					if condMatches(prevVal, dirCond, numCond) {
						nextTargets[prevVal] = true
					}
				}
				// 2. Se l'istruzione è stata saltata (la condizione era falsa)
				if !condMatches(afterVal, dirCond, numCond) {
					nextTargets[afterVal] = true
				}
			}
		} else {
			n, err := fmt.Sscanf(line, "acc = %s %c %s", &op1, &segno, &op2)
			if err != nil || n < 3 {
				continue
			}
			for afterVal := range targets {
				if prevVal, ok := invertOp(afterVal, op1, segno, op2); ok {
					nextTargets[prevVal] = true
				}
			}
		}

		targets = nextTargets
		logf("[riga %d] %q -> %d valori possibili\n", i, line, len(targets))
	}

	return len(targets)
}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	filename := filepath.Base(dir) + ".txt"
	if len(os.Args) > 1 {
		filename = "test.txt"
		debug = true
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	fmt.Println("SolveA:", SolveA(string(data)))
	fmt.Println("SolveB:", SolveB(string(data)))
}
