package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Circle struct {
	Radius float64
}

type Triangle struct {
	Base, Height float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (t Triangle) Area() float64 {
	return (t.Base * t.Height) / 2
}

func show(value any) {
	fmt.Printf("Wert: %v, Typ: %T\n", value, value)
}

func main() {
	shapes := []Shape{
		Circle{Radius: 3},
		Triangle{Base: 4, Height: 2},
	}

	for _, s := range shapes {
		show(s)
		show(s.Area())
	}

}
