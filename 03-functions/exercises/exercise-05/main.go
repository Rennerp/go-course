package main

import "fmt"

func normalizeStatus(status string) string {
	return status
}

func calculateTotal(quantity int, unitPrice float64) float64 {
	return 0
}

func buildSummary(orderID string, total float64, status string) string {
	return ""
}

func main() {
	status := normalizeStatus("paid")
	total := calculateTotal(3, 19.99)
	fmt.Println(buildSummary("ORD-88", total, status))
}
