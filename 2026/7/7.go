package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type point struct {
	x int
	y int
}

type From struct {
	target string
	x      int
	y      int
	from   string
}

type Between struct {
	target string
	a      string
	b      string
}

func (f From) String() string {
	return fmt.Sprintf("{%s is %+d,%+d from %s}", f.target, f.x, f.y, f.from)
}

func (b Between) String() string {
	return fmt.Sprintf("{%s between %s and %s}", b.target, b.a, b.b)
}

func formatPosEstatte(m map[string]point) string {
	var parts []string
	for k, v := range m {
		parts = append(parts, fmt.Sprintf("%s: (%d,%d)", k, v.x, v.y))
	}
	return "map[" + strings.Join(parts, ", ") + "]"
}

func formatPosFrom(fs []From) string {
	var parts []string
	for _, f := range fs {
		parts = append(parts, f.String())
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func formatPosBetween(bs []Between) string {
	var parts []string
	for _, b := range bs {
		parts = append(parts, b.String())
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func leggiInput(input string) (map[string]point, []From, []Between) {
	posEstatte := make(map[string]point)
	var fromRules []From
	var betweenRules []Between

	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.Contains(line, "is at") {
			var c string
			var x, y int
			fmt.Sscanf(line, "%s is at %d,%d", &c, &x, &y)
			posEstatte[c] = point{x, y}
		} else if strings.Contains(line, "from") {
			var c string
			var x, y int
			var from string
			fmt.Sscanf(line, "%s is %d,%d from %s", &c, &x, &y, &from)
			fromRules = append(fromRules, From{target: c, x: x, y: y, from: from})
		} else if strings.Contains(line, "between") {
			var target, a, b string
			fmt.Sscanf(line, "%s is between %s and %s", &target, &a, &b)
			betweenRules = append(betweenRules, Between{target: target, a: a, b: b})
		}
	}

	return posEstatte, fromRules, betweenRules
}

func connectAdjacent(adjacent map[string]map[string]struct{}, names ...string) {
	for _, name := range names {
		if adjacent[name] == nil {
			adjacent[name] = make(map[string]struct{})
		}
		for _, other := range names {
			if name != other {
				adjacent[name][other] = struct{}{}
			}
		}
	}
}

func buildAdjacency(fromRules []From, betweenRules []Between) map[string]map[string]struct{} {
	adjacent := make(map[string]map[string]struct{})
	for _, rule := range fromRules {
		connectAdjacent(adjacent, rule.target, rule.from)
	}
	for _, rule := range betweenRules {
		connectAdjacent(adjacent, rule.target, rule.a, rule.b)
	}
	return adjacent
}

func reachableNames(goal string, adjacent map[string]map[string]struct{}) map[string]struct{} {
	seen := map[string]struct{}{goal: {}}
	queue := []string{goal}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for next := range adjacent[current] {
			if _, visited := seen[next]; visited {
				continue
			}
			seen[next] = struct{}{}
			queue = append(queue, next)
		}
	}
	return seen
}

func unknownComponent(goal string, positions map[string]point, fromRules []From, betweenRules []Between) []string {
	adjacent := buildAdjacency(fromRules, betweenRules)
	reachable := reachableNames(goal, adjacent)
	unknown := make([]string, 0, len(reachable))
	for name := range reachable {
		if _, known := positions[name]; known {
			continue
		}
		unknown = append(unknown, name)
	}
	sort.Strings(unknown)
	return unknown
}

func addEquationTerm(row []float64, indexes map[string]int, positions map[string]point, name string, coefficient float64) {
	if index, unknown := indexes[name]; unknown {
		row[index] += coefficient
		return
	}

	position, known := positions[name]
	if !known {
		panic("missing position for equation variable " + name)
	}
	row[len(row)-2] -= coefficient * float64(position.x)
	row[len(row)-1] -= coefficient * float64(position.y)
}

func ruleTouchesUnknown(indexes map[string]int, names ...string) bool {
	for _, name := range names {
		if _, unknown := indexes[name]; unknown {
			return true
		}
	}
	return false
}

func fromEquation(rule From, indexes map[string]int, positions map[string]point, variableCount int) []float64 {
	row := make([]float64, variableCount+2)
	row[variableCount] = float64(rule.x)
	row[variableCount+1] = float64(rule.y)
	addEquationTerm(row, indexes, positions, rule.target, 1)
	addEquationTerm(row, indexes, positions, rule.from, -1)
	return row
}

func betweenEquation(rule Between, indexes map[string]int, positions map[string]point, variableCount int) []float64 {
	row := make([]float64, variableCount+2)
	addEquationTerm(row, indexes, positions, rule.target, 2)
	addEquationTerm(row, indexes, positions, rule.a, -1)
	addEquationTerm(row, indexes, positions, rule.b, -1)
	return row
}

func buildEquationRows(indexes map[string]int, positions map[string]point, fromRules []From, betweenRules []Between) [][]float64 {
	variableCount := len(indexes)
	rows := make([][]float64, 0, len(fromRules)+len(betweenRules))
	for _, rule := range fromRules {
		if !ruleTouchesUnknown(indexes, rule.target, rule.from) {
			continue
		}
		rows = append(rows, fromEquation(rule, indexes, positions, variableCount))
	}
	for _, rule := range betweenRules {
		if !ruleTouchesUnknown(indexes, rule.target, rule.a, rule.b) {
			continue
		}
		rows = append(rows, betweenEquation(rule, indexes, positions, variableCount))
	}
	return rows
}

const linearEpsilon = 1e-9

func findPivotRow(rows [][]float64, startRow, column int) int {
	best := startRow
	for candidate := startRow + 1; candidate < len(rows); candidate++ {
		if math.Abs(rows[candidate][column]) > math.Abs(rows[best][column]) {
			best = candidate
		}
	}
	return best
}

func normalizePivotRow(row []float64, column, variableCount int) {
	pivot := row[column]
	for c := column; c < variableCount+2; c++ {
		row[c] /= pivot
	}
}

func subtractScaledRow(target, pivot []float64, factor float64, column, variableCount int) {
	for c := column; c < variableCount+2; c++ {
		target[c] -= factor * pivot[c]
	}
}

func eliminatePivotColumn(rows [][]float64, pivotRow, column, variableCount int) {
	for r := range rows {
		if r == pivotRow {
			continue
		}
		factor := rows[r][column]
		if math.Abs(factor) < linearEpsilon {
			continue
		}
		subtractScaledRow(rows[r], rows[pivotRow], factor, column, variableCount)
	}
}

func inconsistentRow(row []float64, variableCount int) bool {
	for column := 0; column < variableCount; column++ {
		if math.Abs(row[column]) >= linearEpsilon {
			return false
		}
	}
	return math.Abs(row[variableCount]) >= linearEpsilon || math.Abs(row[variableCount+1]) >= linearEpsilon
}

func reduceLinearSystem(rows [][]float64, variableCount int) ([]int, bool) {
	pivotRows := make([]int, variableCount)
	for i := range pivotRows {
		pivotRows[i] = -1
	}

	pivotRow := 0
	for column := 0; column < variableCount && pivotRow < len(rows); column++ {
		best := findPivotRow(rows, pivotRow, column)
		if math.Abs(rows[best][column]) < linearEpsilon {
			continue
		}
		rows[pivotRow], rows[best] = rows[best], rows[pivotRow]
		normalizePivotRow(rows[pivotRow], column, variableCount)
		eliminatePivotColumn(rows, pivotRow, column, variableCount)
		pivotRows[column] = pivotRow
		pivotRow++
	}

	for _, row := range rows {
		if inconsistentRow(row, variableCount) {
			return nil, true
		}
	}
	return pivotRows, false
}

func uniqueGoalRow(goal string, indexes map[string]int, pivotRows []int, rows [][]float64) ([]float64, bool) {
	goalColumn, exists := indexes[goal]
	if !exists || pivotRows[goalColumn] == -1 {
		return nil, false
	}

	goalRow := rows[pivotRows[goalColumn]]
	for column, row := range pivotRows {
		if row == -1 && math.Abs(goalRow[column]) >= linearEpsilon {
			return nil, false
		}
	}
	return goalRow, true
}

func pointFromRow(row []float64, variableCount int) (point, bool) {
	x, y := row[variableCount], row[variableCount+1]
	if math.Abs(x-math.Round(x)) >= linearEpsilon || math.Abs(y-math.Round(y)) >= linearEpsilon {
		return point{}, false
	}
	return point{x: int(math.Round(x)), y: int(math.Round(y))}, true
}

func solveLinearPoint(goal string, positions map[string]point, fromRules []From, betweenRules []Between) (point, bool) {
	variableNames := unknownComponent(goal, positions, fromRules, betweenRules)
	indexes := make(map[string]int, len(variableNames))
	for i, name := range variableNames {
		indexes[name] = i
	}

	rows := buildEquationRows(indexes, positions, fromRules, betweenRules)
	pivotRows, inconsistent := reduceLinearSystem(rows, len(variableNames))
	if inconsistent {
		panic("inconsistent location instructions")
	}

	goalRow, unique := uniqueGoalRow(goal, indexes, pivotRows, rows)
	if !unique {
		return point{}, false
	}
	return pointFromRow(goalRow, len(variableNames))
}

func resolvePoint(goal string, posEstatte map[string]point, fromRules []From, betweenRules []Between) (point, bool) {
	if p, ok := posEstatte[goal]; ok {
		return p, true
	}

	rounds := 0
	for {
		rounds++
		progress := propagateFromRules(posEstatte, fromRules)
		if propagateBetweenRules(posEstatte, betweenRules) {
			progress = true
		}

		if p, ok := posEstatte[goal]; ok {
			fmt.Printf("[fixed-point] found %s in %d rounds (known=%d)\n", goal, rounds, len(posEstatte))
			return p, true
		}

		if !progress {
			if p, ok := solveLinearPoint(goal, posEstatte, fromRules, betweenRules); ok {
				fmt.Printf("[linear] found %s after %d rounds (known=%d)\n", goal, rounds, len(posEstatte))
				return p, true
			}
			fmt.Printf("[fixed-point] stalled on %s after %d rounds (known=%d)\n", goal, rounds, len(posEstatte))
			return point{}, false
		}
	}
}

func propagateFromRules(positions map[string]point, rules []From) bool {
	progress := false
	for _, rule := range rules {
		fromPos, hasFrom := positions[rule.from]
		targetPos, hasTarget := positions[rule.target]
		if hasFrom && !hasTarget {
			positions[rule.target] = point{fromPos.x + rule.x, fromPos.y + rule.y}
			progress = true
		} else if hasTarget && !hasFrom {
			positions[rule.from] = point{targetPos.x - rule.x, targetPos.y - rule.y}
			progress = true
		}
	}
	return progress
}

func propagateBetweenRules(positions map[string]point, rules []Between) bool {
	progress := false
	for _, rule := range rules {
		targetPos, hasTarget := positions[rule.target]
		aPos, hasA := positions[rule.a]
		bPos, hasB := positions[rule.b]
		switch {
		case hasA && hasB && !hasTarget:
			positions[rule.target] = point{(aPos.x + bPos.x) / 2, (aPos.y + bPos.y) / 2}
			progress = true
		case hasTarget && hasA && !hasB:
			positions[rule.b] = point{2*targetPos.x - aPos.x, 2*targetPos.y - aPos.y}
			progress = true
		case hasTarget && hasB && !hasA:
			positions[rule.a] = point{2*targetPos.x - bPos.x, 2*targetPos.y - bPos.y}
			progress = true
		}
	}
	return progress
}

func SolveA(input string, test bool, startPointA string) point {
	posEstatte, fromRules, betweenRules := leggiInput(input)

	if test {
		fmt.Println("Initial posEstatte:", formatPosEstatte(posEstatte))
		fmt.Println("Initial fromRules:", formatPosFrom(fromRules))
		fmt.Println("Initial betweenRules:", formatPosBetween(betweenRules))
	}

	p, ok := resolvePoint(startPointA, posEstatte, fromRules, betweenRules)
	if !ok {
		panic("err: could not calculate position for " + startPointA)
	}
	return p
}

func SolveB(input string, startPointB string) point {
	posEstatte, fromRules, betweenRules := leggiInput(input)
	p, ok := resolvePoint(startPointB, posEstatte, fromRules, betweenRules)
	if !ok {
		panic("err: could not calculate position for " + startPointB)
	}
	return p
}

func main() {
	test := false
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	filename := filepath.Base(dir) + ".txt"
	if len(os.Args) > 1 {
		test = true
		filename = "test.txt"
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	startPointA := "SHOVEL"
	startPointB := "X"
	fmt.Println("SolveA:", SolveA(string(data), test, startPointA))
	fmt.Println("SolveB:", SolveB(string(data), startPointB))
}
