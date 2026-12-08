package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	ch := make(chan int, 1)

	go func() {
		time.Sleep(200 * time.Millisecond)
		if rand.Intn(2) == 0 {
			ch <- rand.Intn(11)
		}
	}()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	timeout := time.After(time.Second)

	for {
		select {
		case n := <-ch:
			fmt.Println("Empfangen:", n)
			return
		case <-ticker.C:
			fmt.Println("Warte auf Ergebnis …")
		case <-timeout:
			fmt.Println("Timeout: Kein Wert empfangen")
			return
		}
	}
}
