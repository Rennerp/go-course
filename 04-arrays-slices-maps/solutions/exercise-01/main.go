package main

import "fmt"

func main() {
	weeklySales := [5]int{4, 6, 3, 7, 5}
	total := 0

	for _, sale := range weeklySales {
		total += sale
	}

	fmt.Println("Total sales:", total)
}
