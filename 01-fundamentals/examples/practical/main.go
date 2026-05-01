package main

import "fmt"

func main() {
	const taxRate = 0.15

	orderID := "ORD-1001"
	customerName := "Ava Stone"
	quantity := 3
	unitPrice := 24.99
	isPriority := true

	subtotal := float64(quantity) * unitPrice
	tax := subtotal * taxRate
	total := subtotal + tax

	fmt.Println("Order:", orderID)
	fmt.Println("Customer:", customerName)
	fmt.Println("Priority shipping:", isPriority)
	fmt.Printf("Subtotal: %.2f\n", subtotal)
	fmt.Printf("Tax: %.2f\n", tax)
	fmt.Printf("Total: %.2f\n", total)
}
