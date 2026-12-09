package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func reverseString(s string) string {
	b := []byte(s)
	for l, r := 0, len(b)-1; l < r; l, r = l+1, r-1 {
		b[l], b[r] = b[r], b[l]
	}
	return string(b)
}

func charAt(pos int64, seed string) byte {
	// Calcola la sequenza di lunghezze fino a superare pos
	type stepInfo struct {
		n       int64
		prevLen int64
		addLen  int64
	}

	curLen := int64(len(seed))
	var steps []stepInfo
	for n := int64(1); curLen < pos; n++ {
		// Al passo n prendiamo n caratteri a partire da n (1-based):
		// indici 1-based da n a 2n-1.
		// Se 2n-1 <= curLen, aggiungiamo n caratteri.
		// Se n <= curLen < 2n-1, aggiungiamo curLen - n + 1 caratteri.
		if n > curLen {
			break
		}
		endSrc := n*2 - 1
		if endSrc > curLen {
			endSrc = curLen
		}
		addLen := endSrc - n + 1
		steps = append(steps, stepInfo{
			n:       n,
			prevLen: curLen,
			addLen:  addLen,
		})
		curLen += addLen
	}

	p := pos
	for i := len(steps) - 1; i >= 0; i-- {
		st := steps[i]
		if p > st.prevLen && p <= st.prevLen+st.addLen {
			// p è stato aggiunto invertendo il segmento [st.n .. st.n + st.addLen - 1]
			p = st.n + (st.prevLen + st.addLen - p)
		}
	}
	return seed[p-1]
}

func SolveA(input string) string {
	seed := ""
	passStart, passLen := 0, 0

	scanner := bufio.NewScanner(strings.NewReader(input))
	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "Seed: %s", &seed)
	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "Password start: %d", &passStart)
	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "Password length: %d", &passLen)

	i := 0
	maxLen := passStart + passLen - 1
	for len(seed) < maxLen {
		i++
		seed += reverseString(seed[i-1 : i-1+i])
	}

	return seed[passStart-1 : maxLen]
}

func SolveB(input string) string {
	seed := ""
	var passStart, passLen int64

	scanner := bufio.NewScanner(strings.NewReader(input))
	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "Seed: %s", &seed)
	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "Password start: %d", &passStart)
	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "Password length: %d", &passLen)

	passStart += 100000000000000

	out := make([]byte, passLen)
	for i := int64(0); i < passLen; i++ {
		out[i] = charAt(passStart+i, seed)
	}
	return string(out)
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
