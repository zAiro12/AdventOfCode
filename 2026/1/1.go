package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("1.txt")
	if err != nil {
		panic(err)
	}

	counts := make(map[int]int)
	for _, value := range strings.Fields(string(data)) {
		id, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	type idCount struct {
		id    int
		count int
	}

	var frequencies []idCount
	for id, count := range counts {
		frequencies = append(frequencies, idCount{id: id, count: count})
	}

	sort.Slice(frequencies, func(i, j int) bool {
		if frequencies[i].count == frequencies[j].count {
			return frequencies[i].id < frequencies[j].id
		}
		return frequencies[i].count > frequencies[j].count
	})

	mostProduct := int64(frequencies[0].id) *
		int64(frequencies[1].id) *
		int64(frequencies[2].id)
	fmt.Printf("Three most common IDs: %d, %d, %d\n",
		frequencies[0].id,
		frequencies[1].id,
		frequencies[2].id,
	)
	fmt.Println("Product:", mostProduct)

	sort.Slice(frequencies, func(i, j int) bool {
		if frequencies[i].count == frequencies[j].count {
			return frequencies[i].id < frequencies[j].id
		}
		return frequencies[i].count < frequencies[j].count
	})

	leastProduct := int64(frequencies[0].id) *
		int64(frequencies[1].id) *
		int64(frequencies[2].id)
	fmt.Printf("Three least common IDs: %d, %d, %d\n",
		frequencies[0].id,
		frequencies[1].id,
		frequencies[2].id,
	)
	fmt.Println("Product:", leastProduct)
}