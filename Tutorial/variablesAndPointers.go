package main

import "fmt"

func main() {
	celsius := 21.5
	fahrenheit := (celsius*9)/5 + 32
	fmt.Println(celsius, fahrenheit)

	hours, minutes := 135/60, 135%60
	fmt.Println("Stunden:", hours, " Minuten:", minutes)
}
