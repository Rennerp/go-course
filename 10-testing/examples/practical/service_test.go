package practical

import "testing"

type notifierMock struct {
	messages []string
}

func (m *notifierMock) Send(message string) error {
	m.messages = append(m.messages, message)
	return nil
}

func TestApprove(t *testing.T) {
	mock := &notifierMock{}
	service := NewOrderService(mock)

	if err := service.Approve("ORD-55"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(mock.messages))
	}
}
