package main

import "fmt"

func subtotal(quantity int, unitPrice float64) float64 {
	return float64(quantity) * unitPrice
}

func shippingCost(isVIP bool) float64 {
	if isVIP {
		return 0
	}

	return 8.99
}

func checkoutTotal(quantity int, unitPrice float64, isVIP bool) float64 {
	return subtotal(quantity, unitPrice) + shippingCost(isVIP)
}

func main() {
	total := checkoutTotal(2, 39.99, true)
	fmt.Printf("Checkout total: %.2f\n", total)
}
