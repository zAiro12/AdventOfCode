package main

import (
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"strings"
)

// parseGrid converte l'input in righe, ignorando eventuali \r e righe vuote finali.
func parseGrid(input string) []string {
	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// rowBits rappresenta una riga come bitset: il bit c è acceso se la colonna c contiene '#'.
type rowBits []uint64

func newRowBits(line string) rowBits {
	b := make(rowBits, (len(line)+63)/64)
	for c := 0; c < len(line); c++ {
		if line[c] == '#' {
			b[c/64] |= 1 << uint(c%64)
		}
	}
	return b
}

func (b rowBits) and(other rowBits) rowBits {
	res := make(rowBits, len(b))
	for i := range b {
		res[i] = b[i] & other[i]
	}
	return res
}

// shiftRight ritorna il bitset shiftato a destra di n bit, trattandolo come un unico numero.
func (b rowBits) shiftRight(n int) rowBits {
	res := make(rowBits, len(b))
	wordShift, bitShift := n/64, uint(n%64)
	for i := 0; i+wordShift < len(b); i++ {
		res[i] = b[i+wordShift] >> bitShift
		if bitShift > 0 && i+wordShift+1 < len(b) {
			res[i] |= b[i+wordShift+1] << (64 - bitShift)
		}
	}
	return res
}

func (b rowBits) popcount() int {
	count := 0
	for _, w := range b {
		count += bits.OnesCount64(w)
	}
	return count
}

// SolveA conta i quadrati allineati agli assi i cui 4 angoli sono '#'
// (il contenuto interno del quadrato non conta, solo gli angoli).
//
// Ogni riga viene rappresentata come bitset: per una coppia di righe (r1, r2)
// con distanza "gap", le colonne marcate in entrambe sono "common = bits[r1] & bits[r2]".
// Un quadrato esiste in colonna c se c e c+gap sono entrambe in "common", il che
// equivale a contare i bit accesi in "common & (common >> gap)". Così il controllo
// sulle colonne diventa un'operazione bit a bit invece di un loop annidato.
func SolveA(input string) int {
	grid := parseGrid(input)
	rows := len(grid)
	if rows == 0 {
		return 0
	}

	bitsPerRow := make([]rowBits, rows)
	for i, line := range grid {
		bitsPerRow[i] = newRowBits(line)
	}

	count := 0
	for r1 := 0; r1 < rows; r1++ {
		for r2 := r1 + 1; r2 < rows; r2++ {
			gap := r2 - r1
			common := bitsPerRow[r1].and(bitsPerRow[r2])
			count += common.and(common.shiftRight(gap)).popcount()
		}
	}
	return count
}

// point rappresenta una cella della griglia (riga, colonna).
type point struct{ r, c int }

// less indica se p precede o nell'ordine (prima per riga, poi per colonna).
func (p point) less(o point) bool {
	return p.r < o.r || (p.r == o.r && p.c < o.c)
}

// SolveB conta tutti i quadrati (anche ruotati) i cui 4 angoli sono '#'.
//
// Un quadrato è definito da un angolo p0 e dal vettore v = p1-p0 verso l'angolo
// successivo p1 (in senso orario). Ruotando v di 90° in senso orario si ottiene
// rot(v) = (v.c, -v.r), che porta da p1 all'angolo successivo p2 = p1+rot(v) e
// da p0 all'ultimo angolo p3 = p0+rot(v). Per contare ogni quadrato una sola
// volta (ha 4 rappresentazioni equivalenti, una per angolo di partenza), si
// considera valida solo quella in cui p0 è il "minimo" tra i 4 angoli (prima
// per riga, poi per colonna).
func SolveB(input string) int {
	grid := parseGrid(input)

	var pts []point
	marked := make(map[point]bool)
	for r, line := range grid {
		for c := 0; c < len(line); c++ {
			if line[c] == '#' {
				p := point{r, c}
				pts = append(pts, p)
				marked[p] = true
			}
		}
	}

	count := 0
	for _, p0 := range pts {
		for _, p1 := range pts {
			if p0 == p1 || !p0.less(p1) {
				continue
			}
			dr, dc := p1.r-p0.r, p1.c-p0.c
			rdr, rdc := dc, -dr
			p2 := point{p1.r + rdr, p1.c + rdc}
			p3 := point{p0.r + rdr, p0.c + rdc}
			if marked[p2] && marked[p3] && p0.less(p2) && p0.less(p3) {
				count++
			}
		}
	}
	return count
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
