package main

import "fmt"

type PaymentProvider interface {
	Charge(amount float64) string
}

type CardProvider struct{}

func (CardProvider) Charge(amount float64) string {
	// TODO: devuelve un mensaje de cobro.
	return ""
}

func main() {
	var provider PaymentProvider = CardProvider{}
	fmt.Println(provider.Charge(59.99))
}
