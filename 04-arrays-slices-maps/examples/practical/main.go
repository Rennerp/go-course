package main

import "fmt"

func main() {
	products := []string{"keyboard", "mouse", "keyboard", "monitor", "mouse"}
	summary := make(map[string]int)

	for _, product := range products {
		summary[product]++
	}

	for product, quantity := range summary {
		fmt.Printf("%s => %d\n", product, quantity)
	}
}
