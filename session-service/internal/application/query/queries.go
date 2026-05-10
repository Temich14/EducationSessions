package query

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/aquilia/education-sessions/session-service/internal/domain"
	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type Queries struct {
	Sessions ports.SessionRepository
	Presence ports.Presence
}

func (q *Queries) GetSession(ctx context.Context, id uuid.UUID) (*domain.Session, error) {
	return q.Sessions.GetByID(ctx, id)
}

func (q *Queries) ListActiveSessions(ctx context.Context, courseID *uuid.UUID, pageSize int32) ([]domain.Session, error) {
	ids, err := q.Presence.ListActiveSessionIDs(ctx, courseID, pageSize)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, 0, len(ids))
	for _, id := range ids {
		s, err := q.Sessions.GetByID(ctx, id)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				continue
			}
			return nil, err
		}
		if s.Status != domain.StatusActive {
			continue
		}
		out = append(out, *s)
	}
	return out, nil
}
