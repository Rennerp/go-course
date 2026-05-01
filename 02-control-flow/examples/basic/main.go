package main

import "fmt"

func main() {
	orderTotal := 125.0
	status := "paid"

	if orderTotal >= 100 {
		fmt.Println("Order qualifies for free shipping")
	} else {
		fmt.Println("Order pays shipping")
	}

	switch status {
	case "created":
		fmt.Println("Order is waiting for payment")
	case "paid":
		fmt.Println("Order is ready for picking")
	default:
		fmt.Println("Order status is unknown")
	}

	for attempt := 1; attempt <= 3; attempt++ {
		fmt.Println("Sync attempt:", attempt)
	}
}
