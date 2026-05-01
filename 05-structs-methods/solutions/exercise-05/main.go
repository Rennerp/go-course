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
	c.Items = append(c.Items, item)
}

func (c Cart) Total() float64 {
	total := 0.0
	for _, item := range c.Items {
		total += float64(item.Quantity) * item.UnitPrice
	}
	return total
}

func main() {
	cart := Cart{}
	cart.Add(CartItem{Name: "Monitor", Quantity: 1, UnitPrice: 249.99})
	cart.Add(CartItem{Name: "Cable", Quantity: 2, UnitPrice: 9.99})
	fmt.Println(cart.Total())
}
