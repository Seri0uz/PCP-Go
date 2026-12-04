package main

import (
	"fmt"
	"math"
	"strings"
)

func letterFrequencies(text string) [26]int {
	var frequencies [26]int
	text = strings.ToLower(text)

	for _, letter := range text {
		if letter >= 97 && letter <= 122 {
			index := letter - 97
			frequencies[index]++
		}
	}

	return frequencies
}

func cosineSimilarity(a []float64, b []float64) float64 {
	var dotProduct float64
	var sumA float64
	var sumB float64

	if len(a) != len(b) {
		return 0
	}

	for i := range a {
		dotProduct += a[i] * b[i]
		sumA += a[i] * a[i]
		sumB += b[i] * b[i]
	}

	if sumA == 0 || sumB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(sumA) * math.Sqrt(sumB))
}

func main() {
	fmt.Println(letterFrequencies("aBBcCc"))
}
