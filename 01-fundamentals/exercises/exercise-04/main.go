package main

import "fmt"

func main() {
	const accountType = "business"

	balance := 1840.75
	isFrozen := false

	// TODO: imprime un resumen legible del estado de la cuenta.
	fmt.Println(accountType, balance, isFrozen)
}
