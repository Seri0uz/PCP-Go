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

func printCountry(c Country) { fmt.Println(c.Name) }

func main() {
	zh := City{"Zürich", 450_000}

	// Nominal: City ist nicht Country, obwohl beide gleich aufgebaut sind
	//printCountry(zh) // Fehler: cannot use zh (variable of struct type City) as Country value in argument to printCountry

	// Explizite Umwandlung ist erlaubt, weil der Aufbau exakt gleich ist.In Java wäre das z.B. nicht möglich.
	printCountry(Country(zh)) // OK
}
