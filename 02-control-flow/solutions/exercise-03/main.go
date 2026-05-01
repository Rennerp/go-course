package main

import "fmt"

func main() {
	orderQuantities := []int{3, 0, 5, 2, 0, 1}
	total := 0

	for _, quantity := range orderQuantities {
		if quantity <= 0 {
			continue
		}

		total += quantity
	}

	fmt.Println("Total valid quantity:", total)
}
