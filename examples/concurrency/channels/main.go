package main

import "fmt"

// Stufe 1: Zahlen erzeugen und an double weitergeben
func generate(nums ...int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()

	return out
}

// Stufe 2: Jede Zahl verdoppeln und an main weitergeben
func double(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			out <- n * 2
		}
	}()

	return out
}

func main() {
	// Stufe 3: Ergebnisse ausgeben.
	for n := range double(generate(1, 2, 3, 4)) {
		fmt.Println(n)
	}
}
