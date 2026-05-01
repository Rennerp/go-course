package main

import "fmt"

func main() {
	messages := make(chan string)

	// TODO: envía un mensaje desde una goroutine y recíbelo aquí.
	fmt.Println(messages)
}
