package main

import "fmt"

type Product struct {
	Name  string
	Stock int
}

func (p Product) Available() bool {
	// TODO: devuelve true si hay stock.
	return false
}

func main() {
	product := Product{Name: "USB Hub", Stock: 4}
	fmt.Println(product.Available())
}
