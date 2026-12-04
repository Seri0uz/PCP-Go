package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	word := "mississippi"
	counts := make(map[string]int)
	for _, r := range word {
		counts[string(r)]++
	}

	for _, letter := range slices.Sorted(maps.Keys(counts)) {
		fmt.Printf("%-2s %d\n", letter, counts[letter])
	}

	words := []string{"go", "map", "slice", "key", "range", "nil", "if"}
	length := make(map[int][]string)

	for _, w := range words {
		length[len(w)] = append(length[len(w)], w)
	}

	for _, n := range slices.Sorted(maps.Keys(length)) {
		fmt.Println(n, length[n])
	}

}
