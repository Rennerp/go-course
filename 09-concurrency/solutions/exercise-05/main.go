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

	for _, orderID := range orders {
		wg.Add(1)

		go func(id string) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				return
			default:
				mu.Lock()
				processed++
				mu.Unlock()
				fmt.Println("processed", id)
			}
		}(orderID)
	}

	wg.Wait()
	fmt.Println("total processed:", processed)
}
