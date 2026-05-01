package main

import "fmt"

func main() {
	skus := []string{"sku-a", "sku-b", "sku-a", "sku-c", "sku-b", "sku-a"}
	summary := make(map[string]int)

	for _, sku := range skus {
		summary[sku]++
	}

	for sku, quantity := range summary {
		fmt.Printf("%s => %d\n", sku, quantity)
	}
}
