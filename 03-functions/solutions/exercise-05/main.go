package main

import (
	"fmt"
	"strings"
)

func normalizeStatus(status string) string {
	return strings.ToUpper(strings.TrimSpace(status))
}

func calculateTotal(quantity int, unitPrice float64) float64 {
	return float64(quantity) * unitPrice
}

func buildSummary(orderID string, total float64, status string) string {
	return fmt.Sprintf("order=%s total=%.2f status=%s", orderID, total, status)
}

func main() {
	status := normalizeStatus("paid")
	total := calculateTotal(3, 19.99)
	fmt.Println(buildSummary("ORD-88", total, status))
}
