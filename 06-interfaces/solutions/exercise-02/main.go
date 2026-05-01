package main

import "fmt"

type DiscountStrategy interface {
	Apply(total float64) float64
}

type VIPDiscount struct{}

func (VIPDiscount) Apply(total float64) float64 {
	return total * 0.85
}

func main() {
	var strategy DiscountStrategy = VIPDiscount{}
	fmt.Println(strategy.Apply(200))
}
