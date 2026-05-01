package main

import "fmt"

func main() {
	messages := make(chan string)

	go func() {
		messages <- "job received"
	}()

	fmt.Println(<-messages)
}
