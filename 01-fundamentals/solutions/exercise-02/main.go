package main

import "fmt"

func main() {
	const taxRate = 0.21

	productName := "Keyboard"
	quantity := 2
	unitPrice := 45.50

	subtotal := float64(quantity) * unitPrice
	tax := subtotal * taxRate
	total := subtotal + tax

	fmt.Printf("%s x%d\n", productName, quantity)
	fmt.Printf("Subtotal: %.2f\n", subtotal)
	fmt.Printf("Tax: %.2f\n", tax)
	fmt.Printf("Total: %.2f\n", total)
}
