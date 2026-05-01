package main

import "fmt"

func main() {
	const shippingCost = 7.50

	orderID := "ORD-2040"
	productName := "USB-C Dock"
	quantity := 1
	unitPrice := 89.99
	customerVIP := true

	subtotal := float64(quantity) * unitPrice
	total := subtotal + shippingCost

	fmt.Printf("Order: %s\n", orderID)
	fmt.Printf("Product: %s\n", productName)
	fmt.Printf("VIP: %t\n", customerVIP)
	fmt.Printf("Subtotal: %.2f\n", subtotal)
	fmt.Printf("Shipping: %.2f\n", shippingCost)
	fmt.Printf("Total: %.2f\n", total)
}
