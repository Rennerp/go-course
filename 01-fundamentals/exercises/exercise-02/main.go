package main

import "fmt"

func main() {
	const taxRate = 0.21

	productName := "Keyboard"
	quantity := 2
	unitPrice := 45.50

	// TODO: calcula subtotal, impuesto y total.
	fmt.Println(productName, quantity, unitPrice, taxRate)
}
