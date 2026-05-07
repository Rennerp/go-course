package main

import "fmt"

func main() {
	const shippingCost = 7.50

	orderID := "ORD-2040"
	productName := "USB-C Dock"
	quantity := 1
	unitPrice := 89.99
	customerVIP := true

	// TODO: calcula el total y muestra un resumen de checkout.
	total := float64(quantity) * unitPrice

	fmt.Printf("Producto: %s\nOrderID: %s\nTotal: %.2f\nStatus VIP: %t", productName, orderID, total, customerVIP)
}
