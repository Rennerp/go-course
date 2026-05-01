package main

import "fmt"

func main() {
	results := make(chan string, 2)

	go func() {
		results <- "inventory synced"
	}()

	go func() {
		results <- "report generated"
	}()

	fmt.Println(<-results)
	fmt.Println(<-results)
}
