package main

import "fmt"

func main() {
	// Slice mit Länge 3 und Kapazität 5 erstellen, auch so etwas möglich a := []int{10, 20, 30}
	a := make([]int, 3, 5)

	// Elemente setzen
	a[0] = 10
	a[1] = 20
	a[2] = 30

	fmt.Println("Slice a:", a)
	fmt.Println("Length:", len(a))
	fmt.Println("Capacity:", cap(a))

	// Elemente hinzufügen
	a = append(a, 40, 50)

	fmt.Println("Slice a:", a)
	fmt.Println("Length:", len(a))
	fmt.Println("Capacity:", cap(a))

	// Teilausschnitt erstellen (gemeinsamer Speicher)
	b := a[1:4]

	// Element verändern
	b[0] = 99

	fmt.Println("Slice a:", a)
	fmt.Println("Slice b:", b)

	// Unabhängige Kopie erstellen
	c := make([]int, len(b))
	copy(c, b)

	// Kopie verändern
	c[0] = 100

	fmt.Println("Slice a:", a)
	fmt.Println("Slice b:", b)
	fmt.Println("Slice c:", c)

	// Slice durchlaufen
	for index, value := range a {
		fmt.Println(index, value)
	}
}
