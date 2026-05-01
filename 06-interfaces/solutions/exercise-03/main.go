package main

import "fmt"

type ProductStore interface {
	FindBySKU(sku string) string
}

type MemoryProductStore struct{}

func (MemoryProductStore) FindBySKU(sku string) string {
	products := map[string]string{
		"sku-1": "Laptop Stand",
		"sku-2": "USB Hub",
	}
	return products[sku]
}

func main() {
	var store ProductStore = MemoryProductStore{}
	fmt.Println(store.FindBySKU("sku-1"))
}
