package consumer

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mikhailshtv/notification-service/internal/model"

	"go.uber.org/zap"
)

type mockMailer struct {
	sendFunc func(to, subject, body string) error
	calls    []mailCall
}

type mailCall struct {
	to      string
	subject string
	body    string
}

func (m *mockMailer) Send(to, subject, body string) error {
	m.calls = append(m.calls, mailCall{to: to, subject: subject, body: body})
	if m.sendFunc != nil {
		return m.sendFunc(to, subject, body)
	}
	return nil
}

func newTestConsumer(m *mockMailer) *Consumer {
	return &Consumer{
		reader: nil,
		mailer: m,
		logger: zap.NewNop(),
	}
}

func marshalEvent(t *testing.T, e model.OrderEvent) []byte {
	t.Helper()
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return b
}

func TestBuildEmail_OrderCreated(t *testing.T) {
	e := model.OrderEvent{
		EventType:   model.OrderEventCreated,
		OrderNumber: 42,
		TotalCost:   74000,
		UserName:    "Ivan Petrov",
	}
	subject, body := buildEmail(e)

	wantSubject := fmt.Sprintf("Заказ #%d создан", e.OrderNumber)
	if subject != wantSubject {
		t.Errorf("subject = %q, want %q", subject, wantSubject)
	}
	if !strings.Contains(body, "Ivan Petrov") {
		t.Error("body: ожидалось имя пользователя")
	}
	if !strings.Contains(body, "42") {
		t.Error("body: ожидался номер заказа")
	}
	if !strings.Contains(body, "740") {
		t.Error("body: ожидалась сумма заказа в рублях")
	}
}

func TestBuildEmail_OrderUpdated(t *testing.T) {
	e := model.OrderEvent{
		EventType:   model.OrderEventUpdated,
		OrderNumber: 7,
		TotalCost:   50000,
		UserName:    "Anna",
	}
	subject, body := buildEmail(e)

	wantSubject := fmt.Sprintf("Заказ #%d изменён", e.OrderNumber)
	if subject != wantSubject {
		t.Errorf("subject = %q, want %q", subject, wantSubject)
	}
	if !strings.Contains(body, "Anna") {
		t.Error("body: ожидалось имя пользователя")
	}
	if !strings.Contains(body, "500") {
		t.Error("body: ожидалась новая сумма в рублях")
	}
}

func TestBuildEmail_OrderStatusChanged(t *testing.T) {
	e := model.OrderEvent{
		EventType:   model.OrderEventStatusChanged,
		OrderNumber: 3,
		Status:      "executed",
		UserName:    "Petr",
	}
	subject, body := buildEmail(e)

	wantSubject := fmt.Sprintf("Статус заказа #%d изменён", e.OrderNumber)
	if subject != wantSubject {
		t.Errorf("subject = %q, want %q", subject, wantSubject)
	}
	if !strings.Contains(body, "executed") {
		t.Error("body: ожидался новый статус")
	}
	if !strings.Contains(body, "Petr") {
		t.Error("body: ожидалось имя пользователя")
	}
}

func TestBuildEmail_UnknownEventType(t *testing.T) {
	e := model.OrderEvent{
		EventType:   "UNKNOWN_EVENT",
		OrderNumber: 99,
		UserName:    "User",
	}
	subject, body := buildEmail(e)

	wantSubject := fmt.Sprintf("Уведомление по заказу #%d", e.OrderNumber)
	if subject != wantSubject {
		t.Errorf("subject = %q, want %q", subject, wantSubject)
	}
	if !strings.Contains(body, "User") {
		t.Error("body: ожидалось имя пользователя")
	}
}

func TestProcessMessage_ValidEvent_SendsCalled(t *testing.T) {
	m := &mockMailer{}
	c := newTestConsumer(m)

	event := model.OrderEvent{
		EventType:   model.OrderEventCreated,
		OrderID:     1,
		OrderNumber: 10,
		TotalCost:   30000,
		UserEmail:   "user@example.com",
		UserName:    "Test User",
		OccurredAt:  time.Now(),
	}

	c.processMessage(marshalEvent(t, event))

	if len(m.calls) != 1 {
		t.Fatalf("Send вызван %d раз, ожидался 1", len(m.calls))
	}
	if m.calls[0].to != event.UserEmail {
		t.Errorf("to = %q, want %q", m.calls[0].to, event.UserEmail)
	}
}

func TestProcessMessage_ValidEvent_SubjectAndBodyCorrect(t *testing.T) {
	m := &mockMailer{}
	c := newTestConsumer(m)

	event := model.OrderEvent{
		EventType:   model.OrderEventUpdated,
		OrderID:     2,
		OrderNumber: 5,
		TotalCost:   15000,
		UserEmail:   "order@test.com",
		UserName:    "Maria",
		OccurredAt:  time.Now(),
	}

	c.processMessage(marshalEvent(t, event))

	if len(m.calls) != 1 {
		t.Fatalf("Send вызван %d раз, ожидался 1", len(m.calls))
	}

	expectedSubject := fmt.Sprintf("Заказ #%d изменён", event.OrderNumber)
	if m.calls[0].subject != expectedSubject {
		t.Errorf("subject = %q, want %q", m.calls[0].subject, expectedSubject)
	}
	if !strings.Contains(m.calls[0].body, "Maria") {
		t.Error("body: ожидалось имя пользователя")
	}
}

func TestProcessMessage_InvalidJSON_SendNotCalled(t *testing.T) {
	m := &mockMailer{}
	c := newTestConsumer(m)

	c.processMessage([]byte(`not valid json`))

	if len(m.calls) != 0 {
		t.Errorf("Send не должен вызываться при невалидном JSON, вызван %d раз", len(m.calls))
	}
}

func TestProcessMessage_EmptyPayload_SendNotCalled(t *testing.T) {
	m := &mockMailer{}
	c := newTestConsumer(m)

	c.processMessage([]byte(``))

	if len(m.calls) != 0 {
		t.Errorf("Send не должен вызываться при пустом сообщении, вызван %d раз", len(m.calls))
	}
}

func TestProcessMessage_MailerError_DoesNotPanic(t *testing.T) {
	m := &mockMailer{
		sendFunc: func(_, _, _ string) error {
			return errors.New("SMTP недоступен")
		},
	}
	c := newTestConsumer(m)

	event := model.OrderEvent{
		EventType:   model.OrderEventCreated,
		OrderNumber: 1,
		UserEmail:   "fail@test.com",
		UserName:    "Fail User",
	}

	c.processMessage(marshalEvent(t, event))

	if len(m.calls) != 1 {
		t.Errorf("Send должен быть вызван 1 раз, вызван %d", len(m.calls))
	}
}

func TestProcessMessage_AllEventTypes_SendCalledOnce(t *testing.T) {
	eventTypes := []model.OrderEventType{
		model.OrderEventCreated,
		model.OrderEventUpdated,
		model.OrderEventStatusChanged,
		"UNKNOWN_EVENT",
	}

	for _, et := range eventTypes {
		t.Run(string(et), func(t *testing.T) {
			m := &mockMailer{}
			c := newTestConsumer(m)

			event := model.OrderEvent{
				EventType:   et,
				OrderNumber: 1,
				UserEmail:   "user@test.com",
				UserName:    "Test",
			}

			c.processMessage(marshalEvent(t, event))

			if len(m.calls) != 1 {
				t.Errorf("Send вызван %d раз, ожидался 1", len(m.calls))
			}
		})
	}
}
