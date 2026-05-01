package main

import "fmt"

type InventoryError struct {
	SKU string
}

func (e InventoryError) Error() string {
	// TODO: devuelve un mensaje útil.
	return ""
}

func main() {
	fmt.Println(InventoryError{SKU: "sku-2"})
}
