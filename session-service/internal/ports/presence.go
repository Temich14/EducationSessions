package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/aquilia/education-sessions/session-service/internal/domain"
)

// Presence maintains realtime session markers in Redis (active sets + recency ordering).
type Presence interface {
	Register(ctx context.Context, s *domain.Session, ttl time.Duration) error
	Refresh(ctx context.Context, sessionID, courseID uuid.UUID, ttl time.Duration) error
	Remove(ctx context.Context, sessionID, courseID uuid.UUID) error
	ListActiveSessionIDs(ctx context.Context, courseID *uuid.UUID, limit int32) ([]uuid.UUID, error)
}
