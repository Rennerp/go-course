package main

import "fmt"

func main() {
	const accountType = "business"

	balance := 1840.75
	isFrozen := false

	// TODO: imprime un resumen legible del estado de la cuenta.
	fmt.Printf("Account type: %s\nBalance: %.2f\nFrozen: %t\n", accountType, balance, isFrozen)
}
