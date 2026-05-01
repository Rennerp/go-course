package main

import (
	"fmt"

	"go-course/08-packages-modules/examples/practical/internal/catalog"
)

func main() {
	store := catalog.NewMemoryStore()
	service := catalog.NewService(store)

	fmt.Println(service.Summary("sku-1"))
}
