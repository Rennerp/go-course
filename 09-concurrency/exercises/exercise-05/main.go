package main

import (
	"context"
	"fmt"
	"sync"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	orders := []string{"ord-1", "ord-2", "ord-3"}
	var wg sync.WaitGroup
	var mu sync.Mutex
	processed := 0

	// TODO: procesa pedidos concurrentemente y protege el contador.
	_ = ctx
	fmt.Println(orders, processed, mu, wg)
}
