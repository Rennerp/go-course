package main

import "fmt"

type InventoryError struct {
	SKU string
}

func (e InventoryError) Error() string {
	return fmt.Sprintf("insufficient stock for %s", e.SKU)
}

func main() {
	fmt.Println(InventoryError{SKU: "sku-2"})
}
