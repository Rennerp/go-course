package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan string)

	// TODO: usa select para esperar respuesta o timeout.
	_ = time.Second
	fmt.Println(done)
}
