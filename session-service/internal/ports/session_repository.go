package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/aquilia/education-sessions/session-service/internal/domain"
)

// SessionRepository persists sessions and coordinates transactional outbox writes (commands).
type SessionRepository interface {
	CreateSession(ctx context.Context, p CreateSessionParams) (*domain.Session, bool, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Session, error)
	Heartbeat(ctx context.Context, id uuid.UUID, at time.Time) (*domain.Session, error)
	EndSession(ctx context.Context, id uuid.UUID, at time.Time) (*domain.Session, error)
	ListStaleActive(ctx context.Context, idleBefore time.Time, limit int32) ([]domain.Session, error)
	ExpireSession(ctx context.Context, id uuid.UUID, at time.Time) (*domain.Session, error)
}

type CreateSessionParams struct {
	RequestID  string
	UserID     uuid.UUID
	CourseID   uuid.UUID
	ResourceID *uuid.UUID
	LaunchType domain.LaunchType
}
