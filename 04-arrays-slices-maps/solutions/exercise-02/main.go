package main

import "fmt"

func main() {
	recentOrders := []string{"ORD-10", "ORD-11"}
	recentOrders = append(recentOrders, "ORD-12", "ORD-13")

	fmt.Println("Orders:", recentOrders)
	fmt.Println("len=", len(recentOrders), "cap=", cap(recentOrders))
}
