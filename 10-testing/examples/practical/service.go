package practical

import "fmt"

type Notifier interface {
	Send(message string) error
}

type OrderService struct {
	notifier Notifier
}

func NewOrderService(notifier Notifier) OrderService {
	return OrderService{notifier: notifier}
}

func (s OrderService) Approve(orderID string) error {
	message := fmt.Sprintf("order %s approved", orderID)
	return s.notifier.Send(message)
}
