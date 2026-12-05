package main

import "fmt"

type Country struct {
	Name       string
	Population int
}

type City struct {
	Name       string
	Population int
}

type CityWithCanton struct {
	Name       string
	Population int
	Canton     string
}

// Erwartet einen namenlosen (anonymen) Struct-Typ
func printName(p struct {
	Name       string
	Population int
}) {
	fmt.Println(p.Name)
}

func main() {
	printName(Country{"Schweiz", 9_000_000}) // OK – gleiche Felder, Typen und Reihenfolge
	printName(City{"Zürich", 450_000})       // OK

	// Anders als in TypeScript: ein zusätzliches Feld passt nicht
	// printName(CityWithCanton{"Bern", 140_000, "BE"}) // Fehler: cannot use CityWithCanton{…} (value of struct type CityWithCanton) as struct{Name string; Population int} value in argument to printName
}
