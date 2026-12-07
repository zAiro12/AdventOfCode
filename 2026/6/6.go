package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type coordinates struct {
	x int
	y int

}
func (c coordinates) String() string {
	return fmt.Sprintf("%d,%d", c.x, c.y)
}

func rimuoviDuplicati(slice []int) []int {
	seen := map[int]bool{}
	result := []int{}
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func sommaDistanze(start int, mappa map[int][]int) int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	tot := 0

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		d := dist[curr]

		for _, next := range mappa[curr] {
			if _, seen := dist[next]; !seen {
				dist[next] = d + 1
				tot += d + 1
				queue = append(queue, next)
			}
		}
	}
	return tot
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func manhattan(a, b coordinates) int {
	return abs(a.x-b.x) + abs(a.y-b.y)
}

func bfsDistanze(start int, grafo map[int][]int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		d := dist[curr]

		for _, next := range grafo[curr] {
			if _, seen := dist[next]; !seen {
				dist[next] = d + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

func buildGraph(input string) map[int][]int {
	grafo := map[int][]int{}
	scanner := bufio.NewScanner(strings.NewReader(input))

	for scanner.Scan() {
		riga := strings.TrimSpace(scanner.Text())
		if riga == "" || !strings.Contains(riga, "-") {
			continue
		}
		parts := strings.SplitN(riga, "-", 2)
		firstNum, _ := strconv.Atoi(strings.TrimSpace(parts[0]))

		for _, strnum := range strings.Split(parts[1], ",") {
			numVal, _ := strconv.Atoi(strings.TrimSpace(strnum))
			grafo[numVal] = append(grafo[numVal], firstNum)
			grafo[firstNum] = append(grafo[firstNum], numVal)
		}
	}

	for key := range grafo {
		grafo[key] = rimuoviDuplicati(grafo[key])
	}
	return grafo
}

func trovaAngolo(grafo map[int][]int) int {
	for id, vicini := range grafo {
		if len(vicini) == 2 {
			return id
		}
	}
	return -1
}

func prossimoVicinoNonUsato(grafo map[int][]int, id int, used map[int]bool, maxGrado int) int {
	for _, vicino := range grafo[id] {
		if used[vicino] {
			continue
		}
		if maxGrado >= 0 && len(grafo[vicino]) > maxGrado {
			continue
		}
		return vicino
	}
	return -1
}

func inserisciCella(grid map[coordinates]int, pos map[int]coordinates, used map[int]bool, r, c, id int) {
	pt := coordinates{x: r, y: c}
	grid[pt] = id
	pos[id] = pt
	used[id] = true
}

func completaPrimaRiga(grafo map[int][]int, grid map[coordinates]int, pos map[int]coordinates, used map[int]bool) int {
	c := 1
	for {
		curr := grid[coordinates{x: 0, y: c}]
		if len(grafo[curr]) == 2 {
			return c + 1
		}
		next := prossimoVicinoNonUsato(grafo, curr, used, 3)
		if next == -1 {
			return c + 1
		}
		c++
		inserisciCella(grid, pos, used, 0, c, next)
	}
}

func adiacenti(grafo map[int][]int, a, b int) bool {
	for _, v := range grafo[a] {
		if v == b {
			return true
		}
	}
	return false
}

func completaRighe(grafo map[int][]int, grid map[coordinates]int, pos map[int]coordinates, used map[int]bool, cols int) {
	for r := 1; ; r++ {
		above := grid[coordinates{x: r - 1, y: 0}]
		firstNext := prossimoVicinoNonUsato(grafo, above, used, -1)
		if firstNext == -1 {
			return
		}
		inserisciCella(grid, pos, used, r, 0, firstNext)

		for col := 1; col < cols; col++ {
			up := grid[coordinates{x: r - 1, y: col}]
			left := grid[coordinates{x: r, y: col - 1}]
			for _, nb := range grafo[up] {
				if !used[nb] && adiacenti(grafo, nb, left) {
					inserisciCella(grid, pos, used, r, col, nb)
					break
				}
			}
		}
	}
}

func ricostruisciGriglia(grafo map[int][]int) map[int]coordinates {
	corner := trovaAngolo(grafo)
	pos := map[int]coordinates{}
	used := map[int]bool{}
	grid := map[coordinates]int{}

	inserisciCella(grid, pos, used, 0, 0, corner)
	inserisciCella(grid, pos, used, 0, 1, grafo[corner][0])

	cols := completaPrimaRiga(grafo, grid, pos, used)
	completaRighe(grafo, grid, pos, used, cols)
	return pos
}

func SolveA(input string) int {
	mappa := buildGraph(input)

	bestNode := 0
	bestDist := -1
	for key := range mappa {
		d := sommaDistanze(key, mappa)
		if bestDist == -1 || d < bestDist {
			bestDist = d
			bestNode = key
		}
	}

	return bestNode
}

func SolveB(input string, test bool) coordinates {
	mappaInput := buildGraph(input)
	local := ricostruisciGriglia(mappaInput)

	var p1, p2, p3 coordinates
	target := 2026

	if test {
		p1 = coordinates{x: 11, y: 20}
		p2 = coordinates{x: 10, y: 22}
		p3 = coordinates{x: 12, y: 20}
		target = 7
	} else {
		p1 = coordinates{x: 47, y: 30}
		p2 = coordinates{x: 29, y: 59}
		p3 = coordinates{x: 56, y: 35}
	}

	for _, id := range []int{1, 2, 3, target} {
		if _, ok := local[id]; !ok {
			panic(fmt.Sprintf("luce %d non trovata nella griglia ricostruita", id))
		}
	}
	l1, l2, l3, lt := local[1], local[2], local[3], local[target]

	dr2, dc2 := l2.x-l1.x, l2.y-l1.y
	dr3, dc3 := l3.x-l1.x, l3.y-l1.y
	det := dr2*dc3 - dr3*dc2
	if det == 0 {
		panic("impossibile orientare la griglia: luci di riferimento allineate")
	}

	dx2, dy2 := p2.x-p1.x, p2.y-p1.y
	dx3, dy3 := p3.x-p1.x, p3.y-p1.y

	ax := (dx2*dc3 - dx3*dc2) / det
	bx := (dr2*dx3 - dr3*dx2) / det
	ay := (dy2*dc3 - dy3*dc2) / det
	by := (dr2*dy3 - dr3*dy2) / det

	drt, dct := lt.x-l1.x, lt.y-l1.y
	return coordinates{
		x: p1.x + ax*drt + bx*dct,
		y: p1.y + ay*drt + by*dct,
	}
}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	filename := filepath.Base(dir) + ".txt"
	test := false
	if len(os.Args) > 1 {
		filename = "test.txt"
		test = true
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	fmt.Println("SolveA:", SolveA(string(data)))
	fmt.Println("SolveB:", SolveB(string(data), test))
}
