package main

import (
	"fmt"
	"time"
)

func delay(delay int64) <-chan int64 {
	ch := make(chan int64)
	go func() {
		time.Sleep(time.Duration(delay) * time.Millisecond)
		fmt.Print(delay)
		ch <- delay
	}()
	return ch
}

func combine(firstCh <-chan int64, secCh <-chan int64) <-chan string {
	ch := make(chan string)
	delay := int64(2000)
	go func() {
		first := <-firstCh
		second := <-secCh
		time.Sleep(time.Duration(delay) * time.Millisecond)
		ch <- fmt.Sprintf("was waiting for %dms", first+second+delay)
	}()
	return ch
}

func main() {
	first := delay(3000)
	second := delay(6000)
	resultCh := combine(first, second)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Print(".")
		case r := <-resultCh:
			fmt.Print(r)
			return
		}
	}
}
