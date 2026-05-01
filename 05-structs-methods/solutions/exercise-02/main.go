package main

import "fmt"

type Product struct {
	Name  string
	Stock int
}

func (p Product) Available() bool {
	return p.Stock > 0
}

func main() {
	product := Product{Name: "USB Hub", Stock: 4}
	fmt.Println(product.Available())
}
