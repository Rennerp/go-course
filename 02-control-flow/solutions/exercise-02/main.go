package main

import "fmt"

func main() {
	shippingType := "express"

	switch shippingType {
	case "same-day":
		fmt.Println("Highest priority")
	case "express":
		fmt.Println("High priority")
	case "standard":
		fmt.Println("Normal priority")
	default:
		fmt.Println("Unknown shipping type")
	}
}
