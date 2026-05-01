package main

import "fmt"

type Product struct {
	Name  string
	Price float64
	Stock int
}

func (p Product) InStock() bool {
	return p.Stock > 0
}

func (p *Product) Restock(units int) {
	p.Stock += units
}

func main() {
	product := Product{Name: "Mechanical Keyboard", Price: 129.99, Stock: 0}
	fmt.Println("Available:", product.InStock())

	product.Restock(5)
	fmt.Println("Stock after restock:", product.Stock)
}
