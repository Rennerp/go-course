package main

import "fmt"

func fetchOrder(orderID string) error {
	return fmt.Errorf("order %s not found", orderID)
}

func processOrder(orderID string) error {
	if err := fetchOrder(orderID); err != nil {
		return fmt.Errorf("process order: %w", err)
	}
	return nil
}

func main() {
	fmt.Println(processOrder("ORD-42"))
}
