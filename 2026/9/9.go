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
	board      map[Point]rune
	maxX, maxY int
}

func leggiInput(input string) Board {
	board := Board{board: map[Point]rune{}, maxX: 0, maxY: 0}
	scanner := bufio.NewScanner(strings.NewReader(input))
	var x, y int
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		if line == "" {
			continue
		}
		for _, r := range line {
			board.board[Point{x, y}] = r
			if x > board.maxX {
				board.maxX = x
			}
			x++
			if y > board.maxY {
				board.maxY = y
			}
		}
		x = 0
		y++
	}
	return board
}

func (b Board) Print() {
	for y := 0; y <= b.maxY; y++ {
		for x := 0; x <= b.maxX; x++ {
			fmt.Print(string(b.board[Point{x, y}]))
		}
		fmt.Println()
	}
}

// bloccati indica, per ciascun lato di pos, se il vicino impedisce il collegamento
// (true = bloccato). Fuori dalla griglia e '#' bloccano sempre, '.' è sempre libero.
func (b Board) bloccati(pos Point) (top, right, bottom, left bool) {
	blocca := func(p Point, collegano string) bool {
		r, ok := b.board[p]
		if !ok || r == '#' {
			return true
		}
		return r != '.' && !strings.ContainsRune(collegano, r)
	}
	top = blocca(Point{pos.x, pos.y - 1}, "|7F")
	right = blocca(Point{pos.x + 1, pos.y}, "-7J")
	bottom = blocca(Point{pos.x, pos.y + 1}, "|LJ")
	left = blocca(Point{pos.x - 1, pos.y}, "-FL")
	return
}

// connessi indica, per ciascun lato di pos, se il vicino è una traccia già collegata a pos.
func (b Board) connessi(pos Point) (top, right, bottom, left bool) {
	collega := func(p Point, collegano string) bool {
		return strings.ContainsRune(collegano, b.board[p])
	}
	top = collega(Point{pos.x, pos.y - 1}, "|7F")
	right = collega(Point{pos.x + 1, pos.y}, "-7J")
	bottom = collega(Point{pos.x, pos.y + 1}, "|LJ")
	left = collega(Point{pos.x - 1, pos.y}, "-FL")
	return
}

// forma restituisce la tessera con i collegamenti indicati, o 0 se i lati veri non sono esattamente due.
func forma(top, right, bottom, left bool) rune {
	switch {
	case top && bottom && !left && !right:
		return '|'
	case left && right && !top && !bottom:
		return '-'
	case bottom && right && !top && !left:
		return 'F'
	case bottom && left && !top && !right:
		return '7'
	case top && right && !bottom && !left:
		return 'L'
	case top && left && !bottom && !right:
		return 'J'
	}
	return 0
}

func shapeDirs(r rune) (top, right, bottom, left bool) {
	switch r {
	case '|':
		return true, false, true, false
	case '-':
		return false, true, false, true
	case 'F':
		return false, true, true, false
	case '7':
		return false, false, true, true
	case 'L':
		return true, true, false, false
	case 'J':
		return true, false, false, true
	}
	return false, false, false, false
}

func (b Board) canPlace(pos Point, r rune) bool {
	t, ri, bo, le := shapeDirs(r)
	checks := [4]struct {
		connects bool
		p        Point
		wants    string
	}{
		{t, Point{pos.x, pos.y - 1}, "|7F"},
		{ri, Point{pos.x + 1, pos.y}, "-7J"},
		{bo, Point{pos.x, pos.y + 1}, "|LJ"},
		{le, Point{pos.x - 1, pos.y}, "-FL"},
	}

	for _, c := range checks {
		nr, ok := b.board[c.p]
		if c.connects {
			if !ok || nr == '#' {
				return false
			}
			if nr != '.' && !strings.ContainsRune(c.wants, nr) {
				return false
			}
			continue
		}
		if ok && nr != '.' && nr != '#' && strings.ContainsRune(c.wants, nr) {
			return false
		}
	}
	return true
}

func (b Board) countNonObstacles() int {
	total := 0
	for y := 0; y <= b.maxY; y++ {
		for x := 0; x <= b.maxX; x++ {
			if b.board[Point{x, y}] != '#' {
				total++
			}
		}
	}
	return total
}

func (b Board) firstTraceAndCount() (Point, int) {
	var start Point
	totalTraces := 0

	for y := 0; y <= b.maxY; y++ {
		for x := 0; x <= b.maxX; x++ {
			p := Point{x, y}
			r := b.board[p]
			if r != '#' && r != '.' {
				if totalTraces == 0 {
					start = p
				}
				totalTraces++
			}
		}
	}
	return start, totalTraces
}

func (b Board) isSingleClosedLoop() bool {
	start, totalTraces := b.firstTraceAndCount()
	if totalTraces == 0 {
		return false
	}

	visited := map[Point]bool{start: true}
	queue := []Point{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		r := b.board[curr]
		t, ri, bo, le := shapeDirs(r)
		neighbors := [4]struct {
			active bool
			p      Point
			wants  string
		}{
			{t, Point{curr.x, curr.y - 1}, "|7F"},
			{ri, Point{curr.x + 1, curr.y}, "-7J"},
			{bo, Point{curr.x, curr.y + 1}, "|LJ"},
			{le, Point{curr.x - 1, curr.y}, "-FL"},
		}

		for _, n := range neighbors {
			if !n.active {
				continue
			}
			nr, ok := b.board[n.p]
			if !ok || nr == '#' || nr == '.' || !strings.ContainsRune(n.wants, nr) {
				return false
			}
			if !visited[n.p] {
				visited[n.p] = true
				queue = append(queue, n.p)
			}
		}
	}

	return len(visited) == totalTraces
}

func (b Board) componentNeighbors(curr Point) (connected []Point, hasOpenEnd, ok bool) {
	t, ri, bo, le := shapeDirs(b.board[curr])
	neighbors := [4]struct {
		active bool
		p      Point
		wants  string
	}{
		{t, Point{curr.x, curr.y - 1}, "|7F"},
		{ri, Point{curr.x + 1, curr.y}, "-7J"},
		{bo, Point{curr.x, curr.y + 1}, "|LJ"},
		{le, Point{curr.x - 1, curr.y}, "-FL"},
	}

	for _, n := range neighbors {
		if !n.active {
			continue
		}
		nr, exists := b.board[n.p]
		if !exists || nr == '#' {
			return nil, false, false
		}
		if nr == '.' {
			hasOpenEnd = true
			continue
		}
		if !strings.ContainsRune(n.wants, nr) {
			return nil, false, false
		}
		connected = append(connected, n.p)
	}
	return connected, hasOpenEnd, true
}

// checkComponentFrom controlla la componente connessa che passa per start.
// Se non ha estremi aperti ('.') è un anello già chiuso: deve includere tutte le celle non-#.
func (b Board) checkComponentFrom(start Point, targetTotal int) (ok bool, isClosed bool) {
	visited := map[Point]bool{start: true}
	queue := []Point{start}
	hasOpenEnd := false

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if b.board[curr] == '.' {
			hasOpenEnd = true
			continue
		}
		neighbors, open, valid := b.componentNeighbors(curr)
		if !valid {
			return false, false
		}
		hasOpenEnd = hasOpenEnd || open
		for _, p := range neighbors {
			if !visited[p] {
				visited[p] = true
				queue = append(queue, p)
			}
		}
	}

	return hasOpenEnd || len(visited) == targetTotal, !hasOpenEnd
}

func (b Board) validShapes(pos Point) []rune {
	var valid []rune
	for _, s := range []rune{'|', '-', 'F', '7', 'L', 'J'} {
		if b.canPlace(pos, s) {
			valid = append(valid, s)
		}
	}
	return valid
}

func (b Board) bestUnknown() (Point, []rune, bool) {
	bestPos := Point{-1, -1}
	var bestShapes []rune

	for y := 0; y <= b.maxY; y++ {
		for x := 0; x <= b.maxX; x++ {
			p := Point{x, y}
			if b.board[p] != '.' {
				continue
			}

			valid := b.validShapes(p)
			if len(valid) <= 1 {
				return p, valid, len(valid) == 1
			}
			if bestPos.x == -1 || len(valid) < len(bestShapes) {
				bestPos, bestShapes = p, valid
			}
		}
	}
	return bestPos, bestShapes, true
}

func (b Board) solveRecursive(targetTotal int) bool {
	bestPos, bestShapes, valid := b.bestUnknown()
	if !valid {
		return false
	}
	if bestPos.x == -1 {
		return b.isSingleClosedLoop()
	}

	for _, s := range bestShapes {
		b.board[bestPos] = s
		ok, isClosed := b.checkComponentFrom(bestPos, targetTotal)
		if ok && (isClosed || b.solveRecursive(targetTotal)) {
			return true
		}
		b.board[bestPos] = '.'
	}

	return false
}

func (b Board) calcPunteggio() int {
	valori := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	var result int
	for pos, r := range b.board {
		result += valori[r] * (1 + pos.y + 1000*pos.x)
	}
	return result
}

func (b Board) deducePunto(pos Point) bool {
	if b.board[pos] != '.' {
		return false
	}

	top, right, bottom, left := b.bloccati(pos)
	shape := forma(!top, !right, !bottom, !left)
	if shape == 0 {
		shape = forma(b.connessi(pos))
	}
	if shape == 0 {
		return false
	}

	b.board[pos] = shape
	return true
}

func (b Board) deduceLocali() {
	for change := true; change; {
		change = false
		for y := 0; y <= b.maxY; y++ {
			for x := 0; x <= b.maxX; x++ {
				if b.deducePunto(Point{x, y}) {
					change = true
				}
			}
		}
	}
}

func SolveA(input string) int {
	board := leggiInput(input)
	board.deduceLocali()
	return board.calcPunteggio()
}

func SolveB(input string) int {
	board := leggiInput(input)
	board.deduceLocali()

	targetTotal := board.countNonObstacles()
	if !board.solveRecursive(targetTotal) {
		fmt.Println("Nessun ciclo chiuso valido trovato")
		return 0
	}

	return board.calcPunteggio()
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
