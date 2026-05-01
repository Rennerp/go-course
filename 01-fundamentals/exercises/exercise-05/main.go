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
	fmt.Println(orderID, productName, quantity, unitPrice, shippingCost, customerVIP)
}
