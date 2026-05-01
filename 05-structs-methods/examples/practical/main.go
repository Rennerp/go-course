package main

import "fmt"

type Customer struct {
	Name  string
	Email string
}

type Address struct {
	City    string
	Country string
}

type Order struct {
	ID        string
	Customer  Customer
	Address   Address
	Quantity  int
	UnitPrice float64
}

func (o Order) Total() float64 {
	return float64(o.Quantity) * o.UnitPrice
}

func (o Order) Summary() string {
	return fmt.Sprintf("%s for %s to %s, %s => %.2f", o.ID, o.Customer.Name, o.Address.City, o.Address.Country, o.Total())
}

func main() {
	order := Order{
		ID:        "ORD-300",
		Customer:  Customer{Name: "Nina Park", Email: "nina@shop.dev"},
		Address:   Address{City: "Auckland", Country: "New Zealand"},
		Quantity:  2,
		UnitPrice: 59.90,
	}

	fmt.Println(order.Summary())
}
