package main

import "fmt"

func main() {
	queue := make(chan string, 2)
	queue <- "email"
	queue <- "report"
	close(queue)

	for job := range queue {
		fmt.Println(job)
	}
}
