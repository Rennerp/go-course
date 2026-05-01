package main

import "fmt"

func main() {
	weeklySales := [3]int{8, 12, 10}
	fmt.Println("Array:", weeklySales)

	orderIDs := []string{"ORD-1", "ORD-2"}
	orderIDs = append(orderIDs, "ORD-3")
	fmt.Println("Slice:", orderIDs, "len=", len(orderIDs), "cap=", cap(orderIDs))

	productStock := map[string]int{
		"SKU-1": 5,
		"SKU-2": 0,
	}

	for sku, stock := range productStock {
		fmt.Println("Map item:", sku, stock)
	}
}
