package main

import (
	"fmt"
	"math"
	"strings"
)

var de = []float64{
	6.51, 1.89, 3.06, 5.08, 17.40, 1.66, 3.01,
	4.76, 7.55, 0.27, 1.21, 3.44, 2.53, 9.78,
	2.51, 0.79, 0.02, 7.00, 7.27, 6.15, 4.35,
	0.67, 1.89, 0.03, 0.04, 1.13,
}

var en = []float64{
	8.17, 1.48, 2.78, 4.25, 12.70, 2.23, 2.02,
	6.09, 6.97, 0.15, 0.77, 4.03, 2.41, 6.75,
	7.51, 1.93, 0.10, 5.99, 6.33, 9.06, 2.76,
	0.98, 2.36, 0.15, 1.97, 0.07,
}

var fr = []float64{
	7.64, 0.90, 3.26, 3.67, 14.00, 1.07, 0.87,
	0.74, 7.53, 0.55, 0.05, 5.46, 2.97, 7.10,
	5.38, 3.02, 1.36, 6.55, 7.95, 7.24, 6.31,
	1.63, 0.11, 0.39, 0.31, 0.14,
}

func letterFrequencies(text string) []float64 {
	frequencies := make([]float64, 26)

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

func detectLanguage(text string) string {
	frequencies := letterFrequencies(text)
	bestLanguage := ""
	bestSimilarity := 0.0

	languages := map[string][]float64{
		"de": de,
		"en": en,
		"fr": fr,
	}

	for language, vector := range languages {
		similarity := cosineSimilarity(frequencies, vector)

		if similarity > bestSimilarity {
			bestLanguage = language
			bestSimilarity = similarity
		}
	}

	return bestLanguage
}

func main() {
	fmt.Println(detectLanguage(
		"Das ist ein deutscher Text mit mehreren Sätzen."))

	fmt.Println(detectLanguage(
		"This is an English text with several sentences."))

	fmt.Println(detectLanguage(
		"Bonjour, je suis très heureux de vous rencontrer."))
}
