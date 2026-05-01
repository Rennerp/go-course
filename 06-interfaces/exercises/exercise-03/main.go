package main

import "fmt"

type ProductStore interface {
	FindBySKU(sku string) string
}

type MemoryProductStore struct{}

func (MemoryProductStore) FindBySKU(sku string) string {
	// TODO: devuelve un nombre de producto para el SKU.
	return ""
}

func main() {
	var store ProductStore = MemoryProductStore{}
	fmt.Println(store.FindBySKU("sku-1"))
}
