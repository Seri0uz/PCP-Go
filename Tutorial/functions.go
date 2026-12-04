package main

import "fmt"

func minMax(first int, rest ...int) (int, int) {
	minNumber := first
	maxNumber := first
	for _, n := range rest {
		if n > maxNumber {
			maxNumber = n
		}
		if n < minNumber {
			minNumber = n
		}
	}
	return minNumber, maxNumber
}

func main() {
	fmt.Println(minMax(4, 9, -2, 7))
}
