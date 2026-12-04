package main

import "fmt"

const secInMin = 60
const hour = secInMin * 60
const hoursInDay = hour * 24
const dayInWeek = hoursInDay * 7

type Level int

const (
	Debug Level = iota + 1
	Info
	Warn
	Error
)

func main() {
	fmt.Println(dayInWeek)

	level := Warn
	fmt.Println(level, level == Error)
}
