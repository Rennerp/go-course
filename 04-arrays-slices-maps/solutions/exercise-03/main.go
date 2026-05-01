package main

import "fmt"

func main() {
	statuses := []string{"paid", "paid", "cancelled", "shipped", "paid"}
	counts := make(map[string]int)

	for _, status := range statuses {
		counts[status]++
	}

	fmt.Println(counts)
}
