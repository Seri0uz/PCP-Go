package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

func callWeatherService(ctx context.Context, number int) Result {
	randWait := rand.Intn(801) + 200
	delay := time.Duration(randWait) * time.Millisecond

	select {
	case <-time.After(delay):
		errChance := rand.Intn(2)
		if errChance == 0 {
			return Result{Error: errors.New("fehler in der celsius berechnung"), Name: number}
		}
		celsius := rand.Intn(100)
		return Result{Celsius: celsius, Name: number}

	case <-ctx.Done():
		return Result{Error: ctx.Err(), Name: number}
	}
}

type Result struct {
	Celsius int
	Error   error
	Name    int
}

func main() {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := make(chan Result, 3)

	for i := range 3 {
		ch <- callWeatherService(ctx, i)
	}

	for r := range ch {
		if r.Error != nil {
			fmt.Println(r.Name, "ist abgebrochen mit Fehler", r.Error)
			continue
		}
		fmt.Println("(", r.Name, ")", r.Celsius, "Grad Celsius")
		return
	}

	fmt.Println("Celsius Berechnung konnte nicht abgerufen werden")
}
