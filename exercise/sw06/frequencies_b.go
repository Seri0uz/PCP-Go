package main

import (
	"fmt"
	"math"
)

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
	fmt.Println(cosineSimilarity([]float64{1, 2, 3, 4}, []float64{4, 3, 2, 1}))
	fmt.Println(cosineSimilarity([]float64{1, 2, 3, 4}, []float64{1, 2, 3, 4}))
	fmt.Println(cosineSimilarity([]float64{0, 1, 0, 0}, []float64{1, 0, 0, 0}))
}
