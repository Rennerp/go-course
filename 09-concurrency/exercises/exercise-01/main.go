package main

import "fmt"

func main() {
	results := make(chan string, 2)

	// TODO: lanza dos goroutines y envía resultados al channel.
	fmt.Println(<-results)
	fmt.Println(<-results)
}
