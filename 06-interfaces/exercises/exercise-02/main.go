package main

import "fmt"

type DiscountStrategy interface {
	Apply(total float64) float64
}

type VIPDiscount struct{}

func (VIPDiscount) Apply(total float64) float64 {
	// TODO: aplica descuento VIP.
	return total
}

func main() {
	var strategy DiscountStrategy = VIPDiscount{}
	fmt.Println(strategy.Apply(200))
}
