package main

import "fmt"

func main() {
	statuses := []string{"paid", "invalid", "packed", "invalid", "shipped"}

	for _, status := range statuses {
		if status == "invalid" {
			continue
		}

		fmt.Println("Valid status:", status)
	}
}
