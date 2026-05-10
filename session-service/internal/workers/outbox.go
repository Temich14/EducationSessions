package workers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type OutboxPublisher struct {
	Outbox   ports.OutboxRepository
	Bus      ports.EventBus
	Topic    string
	Batch    int32
	Interval time.Duration
	Logger   *zap.Logger
}

func (w *OutboxPublisher) Run(ctx context.Context) {
	if w.Batch <= 0 {
		w.Batch = 50
	}
	if w.Interval <= 0 {
		w.Interval = time.Second
	}
	t := time.NewTicker(w.Interval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.flush(ctx)
		}
	}
}

func (w *OutboxPublisher) flush(ctx context.Context) {
	rows, err := w.Outbox.ListPending(ctx, w.Batch)
	if err != nil {
		w.Logger.Error("outbox list failed", zap.Error(err))
		return
	}
	for _, row := range rows {
		pubCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := w.Bus.Publish(pubCtx, w.Topic, row.AggregateID, row.Payload)
		cancel()
		if err != nil {
			w.Logger.Warn("kafka publish failed, will retry",
				zap.Int64("outbox_id", row.ID),
				zap.String("event_type", row.EventType),
				zap.Error(err))
			continue
		}
		if err := w.Outbox.MarkPublished(ctx, row.ID, time.Now().UTC()); err != nil {
			w.Logger.Error("mark published failed", zap.Int64("outbox_id", row.ID), zap.Error(err))
		}
	}
}
