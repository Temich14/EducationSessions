package ports

import (
	"context"
	"time"
)

type OutboxRecord struct {
	ID          int64
	AggregateID string
	EventType   string
	Payload     []byte
	CreatedAt   time.Time
}

// OutboxRepository is used by the publisher worker (outside command transactions).
type OutboxRepository interface {
	ListPending(ctx context.Context, limit int32) ([]OutboxRecord, error)
	MarkPublished(ctx context.Context, id int64, at time.Time) error
}
