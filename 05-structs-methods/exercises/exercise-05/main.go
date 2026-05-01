package main

import "fmt"

type CartItem struct {
	Name      string
	Quantity  int
	UnitPrice float64
}

type Cart struct {
	Items []CartItem
}

func (c *Cart) Add(item CartItem) {
	// TODO: agrega el item al carrito.
}

func (c Cart) Total() float64 {
	return 0
}

func main() {
	cart := Cart{}
	cart.Add(CartItem{Name: "Monitor", Quantity: 1, UnitPrice: 249.99})
	cart.Add(CartItem{Name: "Cable", Quantity: 2, UnitPrice: 9.99})
	fmt.Println(cart.Total())
}
