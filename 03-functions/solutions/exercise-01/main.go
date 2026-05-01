package main

import "fmt"

func applyDiscount(total float64, percent float64) float64 {
	return total - (total * percent)
}

func main() {
	fmt.Println(applyDiscount(250, 0.15))
}
