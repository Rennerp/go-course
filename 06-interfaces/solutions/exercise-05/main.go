package main

import "fmt"

type Queue interface {
	Pull() string
}

type MemoryQueue struct {
	jobs []string
}

func (q *MemoryQueue) Pull() string {
	if len(q.jobs) == 0 {
		return "no jobs"
	}

	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	return job
}

func processNextJob(queue Queue) {
	fmt.Println(queue.Pull())
}

func main() {
	queue := &MemoryQueue{jobs: []string{"resize-image", "send-email"}}
	processNextJob(queue)
}
