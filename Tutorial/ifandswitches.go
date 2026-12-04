package main

import "fmt"

func main() {
	year := 1900
	if year%4 == 0 && year%100 != 0 || year%100 == 0 && year%400 == 0 {
		fmt.Println("Year is a leap")
	} else {
		fmt.Println("Year is not a leap")
	}
}
