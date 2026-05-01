package main

import "fmt"

func main() {
	statuses := []string{"paid", "invalid", "packed", "invalid", "shipped"}

	// TODO: usa continue para ignorar "invalid".
	for _, status := range statuses {
		fmt.Println(status)
	}
}
