package main

import "fmt"

func main() {
	statuses := []string{"paid", "cancelled", "paid", "fraud", "packed"}
	processed := 0

	for _, status := range statuses {
		if status == "cancelled" {
			// Un pedido cancelado no debe seguir en el pipeline.
			continue
		}

		if status == "fraud" {
			fmt.Println("Critical alert: stop processing queue")
			break
		}

		fmt.Println("Processed order with status:", status)
		processed++
	}

	fmt.Println("Total processed:", processed)
}
