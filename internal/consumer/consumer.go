package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mikhailshtv/notification-service/internal/mailer"
	"github.com/mikhailshtv/notification-service/internal/model"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Consumer struct {
	reader *kafka.Reader
	mailer mailer.Mailer
	logger *zap.Logger
}

func New(brokers []string, topic, groupID string, m mailer.Mailer, log *zap.Logger) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	return &Consumer{reader: r, mailer: m, logger: log}
}

func (c *Consumer) Run(ctx context.Context) {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.logger.Info("consumer shutting down")
				return
			}
			c.logger.Error("kafka read error", zap.Error(err))
			continue
		}
		c.processMessage(msg.Value)
	}
}

func (c *Consumer) processMessage(data []byte) {
	var event model.OrderEvent
	if err := json.Unmarshal(data, &event); err != nil {
		c.logger.Error("failed to unmarshal event",
			zap.Error(err),
			zap.ByteString("message", data),
		)
		return
	}

	subject, body := buildEmail(event)
	if err := c.mailer.Send(event.UserEmail, subject, body); err != nil {
		c.logger.Error("failed to send email",
			zap.String("event_type", string(event.EventType)),
			zap.Int("order_id", event.OrderID),
			zap.String("email", event.UserEmail),
			zap.Error(err),
		)
	} else {
		c.logger.Info("email sent",
			zap.String("event_type", string(event.EventType)),
			zap.Int("order_id", event.OrderID),
			zap.String("email", event.UserEmail),
		)
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

func buildEmail(e model.OrderEvent) (subject, body string) {
	rubles := e.TotalCost / 100
	switch e.EventType {
	case model.OrderEventCreated:
		subject = fmt.Sprintf("Заказ #%d создан", e.OrderNumber)
		body = fmt.Sprintf(
			"Здравствуйте, %s!\n\nВаш заказ #%d успешно создан.\nСумма: %d руб.\n",
			e.UserName, e.OrderNumber, rubles,
		)
	case model.OrderEventUpdated:
		subject = fmt.Sprintf("Заказ #%d изменён", e.OrderNumber)
		body = fmt.Sprintf(
			"Здравствуйте, %s!\n\nВаш заказ #%d был изменён.\nНовая сумма: %d руб.\n",
			e.UserName, e.OrderNumber, rubles,
		)
	case model.OrderEventStatusChanged:
		subject = fmt.Sprintf("Статус заказа #%d изменён", e.OrderNumber)
		body = fmt.Sprintf(
			"Здравствуйте, %s!\n\nСтатус вашего заказа #%d изменён на: %s.\n",
			e.UserName, e.OrderNumber, e.Status,
		)
	default:
		subject = fmt.Sprintf("Уведомление по заказу #%d", e.OrderNumber)
		body = fmt.Sprintf(
			"Здравствуйте, %s!\n\nПроизошло событие с вашим заказом #%d.\n",
			e.UserName, e.OrderNumber,
		)
	}
	return
}
