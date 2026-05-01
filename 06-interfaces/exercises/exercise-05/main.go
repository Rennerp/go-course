package main

import "fmt"

type Queue interface {
	Pull() string
}

type MemoryQueue struct {
	jobs []string
}

func (q *MemoryQueue) Pull() string {
	// TODO: devuelve el primer job disponible.
	return ""
}

func processNextJob(queue Queue) {
	fmt.Println(queue.Pull())
}

func main() {
	queue := &MemoryQueue{jobs: []string{"resize-image", "send-email"}}
	processNextJob(queue)
}
