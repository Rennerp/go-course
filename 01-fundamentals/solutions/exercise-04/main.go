package main

import "fmt"

func main() {
	const accountType = "business"

	balance := 1840.75
	isFrozen := false

	fmt.Printf("Account type: %s\n", accountType)
	fmt.Printf("Balance: %.2f\n", balance)
	fmt.Printf("Frozen: %t\n", isFrozen)
}
