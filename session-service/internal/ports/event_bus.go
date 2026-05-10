package ports

import "context"

// EventBus publishes committed domain notifications (used by outbox worker).
type EventBus interface {
	Publish(ctx context.Context, topic, key string, value []byte) error
}
