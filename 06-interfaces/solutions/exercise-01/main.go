package main

import "fmt"

type Notifier interface {
	Send(message string) error
}

type SlackNotifier struct{}

func (SlackNotifier) Send(message string) error {
	fmt.Println("slack:", message)
	return nil
}

func main() {
	var notifier Notifier = SlackNotifier{}
	fmt.Println(notifier.Send("deployment finished"))
}
