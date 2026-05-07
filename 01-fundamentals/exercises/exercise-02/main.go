package main

import "fmt"

func main() {
	const taxRate = 0.21

	productName := "Keyboard"
	quantity := 2
	unitPrice := 45.50

	subtotal := float64(quantity) * unitPrice
	impuesto := subtotal * 0.21
	total := subtotal + impuesto
	// TODO: calcula subtotal, impuesto y total.
	fmt.Println("Producto", productName)
	fmt.Println("Subtotal: ", subtotal)
	fmt.Println("Impuesto: ", impuesto)
	fmt.Println("Total: ", total)
}
