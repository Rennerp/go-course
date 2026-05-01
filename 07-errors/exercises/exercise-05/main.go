package main

import "fmt"

func fetchOrder(orderID string) error {
	_ = orderID
	return fmt.Errorf("not implemented")
}

func processOrder(orderID string) error {
	// TODO: envuelve el error de fetchOrder con más contexto.
	return fetchOrder(orderID)
}

func main() {
	fmt.Println(processOrder("ORD-42"))
}
