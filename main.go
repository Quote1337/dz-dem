package main

import "fmt"

const (
	USDToEUR = 0.85
	USDToRUB = 80.4
)

func main() {
	EURToRUB := USDToRUB / USDToEUR

	fmt.Println("1 EUR =", EURToRUB, "RUB")
}
