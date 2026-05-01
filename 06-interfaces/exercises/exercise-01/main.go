package main

import "fmt"

type Notifier interface {
	Send(message string) error
}

type SlackNotifier struct{}

func (SlackNotifier) Send(message string) error {
	// TODO: imprime el mensaje como si fuera un envío a Slack.
	return nil
}

func main() {
	var notifier Notifier = SlackNotifier{}
	fmt.Println(notifier.Send("deployment finished"))
}
