package main

import "fmt"

type Customer struct {
	Name string
}

type Address struct {
	City string
}

type Order struct {
	ID       string
	Customer Customer
	Address  Address
}

func main() {
	order := Order{
		ID:       "ORD-777",
		Customer: Customer{Name: "Leo"},
		Address:  Address{City: "Wellington"},
	}

	// TODO: imprime un resumen que use composición.
	fmt.Println(order)
}
