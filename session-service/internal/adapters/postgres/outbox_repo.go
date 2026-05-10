package postgres

import (
	"context"
	"time"

	"github.com/aquilia/education-sessions/session-service/internal/adapters/postgres/pgconv"
	"github.com/aquilia/education-sessions/session-service/internal/adapters/postgres/sqlc"
	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type OutboxRepository struct {
	q *db.Queries
}

func NewOutboxRepository(q *db.Queries) *OutboxRepository {
	return &OutboxRepository{q: q}
}

var _ ports.OutboxRepository = (*OutboxRepository)(nil)

func (o *OutboxRepository) ListPending(ctx context.Context, limit int32) ([]ports.OutboxRecord, error) {
	rows, err := o.q.ListPendingOutbox(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]ports.OutboxRecord, 0, len(rows))
	for _, r := range rows {
		out = append(out, ports.OutboxRecord{
			ID:          r.ID,
			AggregateID: pgconv.ToUUID(r.AggregateID).String(),
			EventType:   r.EventType,
			Payload:     r.Payload,
			CreatedAt:   pgconv.ToTime(r.CreatedAt),
		})
	}
	return out, nil
}

func (o *OutboxRepository) MarkPublished(ctx context.Context, id int64, at time.Time) error {
	return o.q.MarkOutboxPublished(ctx, db.MarkOutboxPublishedParams{
		ID:          id,
		PublishedAt: pgconv.TimeUTC(at),
	})
}
