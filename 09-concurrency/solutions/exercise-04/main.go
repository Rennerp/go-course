package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond)
		done <- "worker finished"
	}()

	select {
	case message := <-done:
		fmt.Println(message)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("timeout waiting for worker")
	}
}
