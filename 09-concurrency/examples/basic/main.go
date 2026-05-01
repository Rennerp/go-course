package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	results := make(chan string, 2)

	workers := []string{"inventory-sync", "email-dispatch"}
	for _, worker := range workers {
		wg.Add(1)

		go func(name string) {
			defer wg.Done()
			results <- name + " done"
		}(worker)
	}

	wg.Wait()
	close(results)

	for result := range results {
		fmt.Println(result)
	}
}
