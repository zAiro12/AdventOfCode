package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const MAX_STEPS = 3

type state struct {
	val, steps int
}

func solvBtnA(current int, action string) int {
	trueAction := action[1 : len(action)-1]
	if trueAction == "bksp" {
		current = current / 10
		return current
	}

	if trueAction == "oct" {
		octStr := strconv.FormatInt(int64(current), 8)
		octNum, _ := strconv.Atoi(octStr)
		return octNum
	}

	if strings.Contains(trueAction, "->") {
		parts := strings.Split(trueAction, "->")
		res := strings.ReplaceAll(strconv.Itoa(current), parts[0], parts[1])
		newNum, _ := strconv.Atoi(res)
		return newNum
	}

	if strings.Contains(trueAction, "/") {
		divisor, _ := strconv.Atoi(trueAction[1:])
		return current / divisor
	}

	if strings.Contains(trueAction, "*") {
		multiplier, _ := strconv.Atoi(trueAction[1:])
		return current * multiplier
	}

	newNum, _ := strconv.Atoi(strconv.Itoa(current) + trueAction)
	return newNum
}
func solvBtnB(current int, action string) int {
	trueAction := action[1 : len(action)-1]
	if trueAction == "bksp" {
		current = current / 10
		return current
	}

	if trueAction == "oct" {
		octStr := strconv.FormatInt(int64(current), 8)
		octNum, _ := strconv.Atoi(octStr)
		if len(octStr) >= 5 {
			return current
		}
		return octNum
	}

	if strings.Contains(trueAction, "->") {
		parts := strings.Split(trueAction, "->")
		res := strings.ReplaceAll(strconv.Itoa(current), parts[0], parts[1])
		newNum, _ := strconv.Atoi(res)
		return newNum
	}

	if strings.Contains(trueAction, "/") {
		divisor, _ := strconv.Atoi(trueAction[1:])
		return current / divisor
	}

	if strings.Contains(trueAction, "*") {
		multiplier, _ := strconv.Atoi(trueAction[1:])
		ris := current * multiplier
		if len(strconv.Itoa(ris)) >= 5 {
			return current
		}
		return ris
	}

	app := strconv.Itoa(current) + trueAction
	if len(app) >= 5 {
		return current
	}
	newNum, _ := strconv.Atoi(app)
	return newNum
}

func SolveA(input string) int {
	bottoni := strings.Fields(input)
	toCheck := []state{{val: 0, steps: 0}}
	checked := map[int]bool{}

	for {
		if len(toCheck) == 0 {
			break
		}

		// prendo numero corrente da controllare
		current := toCheck[0]
		toCheck = toCheck[1:]

		// aggiungi numeri da controllare successivi a toCheck
		checked[current.val] = true

		for _, action := range bottoni {
			newNum := solvBtnA(current.val, action)
			if current.steps < MAX_STEPS {
				toCheck = append(toCheck, state{val: newNum, steps: current.steps + 1})
			}
		}

	}
	sum := 0
	for num := range checked {
		sum += num
	}
	return sum
}

func SolveB(input string) int {
	bottoni := strings.Fields(input)
	toCheck := []state{{val: 0, steps: 0}}
	checked := map[int]bool{}
	visited := map[int]bool{}

	for {
		if len(toCheck) == 0 {
			break
		}

		// prendo numero corrente da controllare
		current := toCheck[0]
		toCheck = toCheck[1:]

		// aggiungi numeri da controllare successivi a toCheck
		checked[current.val] = true

		for _, action := range bottoni {
			newNum := solvBtnB(current.val, action)
			if !visited[newNum] {
				toCheck = append(toCheck, state{val: newNum, steps: current.steps + 1})
				visited[newNum] = true
			}
		}

	}
	sum := 0
	for num := range checked {
		sum += num
	}
	return sum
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
