package main

import "fmt"

func main() {
	// Map erstellen
	ages := make(map[string]int)

	// Schlüssel-Wert-Paare hinzufügen
	ages["Anna"] = 25
	ages["Peter"] = 30
	ages["Lisa"] = 22

	// Wert abrufen
	fmt.Println("Anna:", ages["Anna"])

	// Wert aktualisieren
	ages["Anna"] = 26

	// Schlüssel-Wert-Paar entfernen
	delete(ages, "Peter")

	// Anzahl der Einträge
	fmt.Println("Length:", len(ages))

	// Map durchlaufen
	for key, value := range ages {
		fmt.Println(key, value)
	}

	// Map leeren
	clear(ages)

	fmt.Println("Length:", len(ages))
}
