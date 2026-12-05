package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Dog struct{}
type Robot struct{}
type Parrot struct{}

func (Dog) Speak() string   { return "Woof" }
func (Robot) Speak() string { return "Beep" }

func (Parrot) Speak() string { return "Hallo" }
func (Parrot) Fly() string   { return "flatter" }

func announce(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	announce(Dog{})    // OK – erfüllt Speaker implizit
	announce(Robot{})  // OK – erfüllt Speaker ebenfalls implizit
	announce(Parrot{}) // OK – hat Speak(), Fly() wird ignoriert
}
