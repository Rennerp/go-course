package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(ctx context.Context, id int, jobs <-chan string, counts *map[string]int, mu *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}

			mu.Lock()
			(*counts)[job]++
			mu.Unlock()

			fmt.Printf("worker %d processed %s\n", id, job)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	jobs := make(chan string, 4)
	counts := make(map[string]int)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for workerID := 1; workerID <= 2; workerID++ {
		wg.Add(1)
		go worker(ctx, workerID, jobs, &counts, &mu, &wg)
	}

	for _, job := range []string{"resize", "email", "resize", "report"} {
		jobs <- job
	}
	close(jobs)

	wg.Wait()
	fmt.Println("summary:", counts)
}
