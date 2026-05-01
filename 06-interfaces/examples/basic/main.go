package main

import "fmt"

type Notifier interface {
	Send(message string) error
}

type EmailNotifier struct{}

func (EmailNotifier) Send(message string) error {
	fmt.Println("email:", message)
	return nil
}

type SMSNotifier struct{}

func (SMSNotifier) Send(message string) error {
	fmt.Println("sms:", message)
	return nil
}

func notifyAll(notifiers []Notifier, message string) {
	for _, notifier := range notifiers {
		_ = notifier.Send(message)
	}
}

func main() {
	notifiers := []Notifier{EmailNotifier{}, SMSNotifier{}}
	notifyAll(notifiers, "order shipped")
}
