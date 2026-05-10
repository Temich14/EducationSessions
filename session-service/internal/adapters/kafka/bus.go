package kafkaadapter

import (
	"context"

	"github.com/segmentio/kafka-go"

	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type Publisher struct {
	w *kafka.Writer
}

func NewPublisher(w *kafka.Writer) *Publisher {
	return &Publisher{w: w}
}

var _ ports.EventBus = (*Publisher)(nil)

func (p *Publisher) Publish(ctx context.Context, topic, key string, value []byte) error {
	return p.w.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: value,
	})
}
