package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/aquilia/education-sessions/session-service/internal/domain"
	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type Commands struct {
	Sessions ports.SessionRepository
	Presence ports.Presence
	TTL      time.Duration
}

func (c *Commands) CreateSession(ctx context.Context, p ports.CreateSessionParams) (*domain.Session, error) {
	sess, idempotent, err := c.Sessions.CreateSession(ctx, p)
	if err != nil {
		return nil, err
	}
	if err := c.Presence.Register(ctx, sess, c.TTL); err != nil {
		return nil, err
	}
	if idempotent {
		return sess, nil
	}
	return sess, nil
}

func (c *Commands) Heartbeat(ctx context.Context, sessionID uuid.UUID) (*domain.Session, error) {
	now := time.Now().UTC()
	sess, err := c.Sessions.Heartbeat(ctx, sessionID, now)
	if err != nil {
		return nil, err
	}
	if err := c.Presence.Refresh(ctx, sess.ID, sess.CourseID, c.TTL); err != nil {
		return nil, err
	}
	return sess, nil
}

func (c *Commands) EndSession(ctx context.Context, sessionID uuid.UUID) (*domain.Session, error) {
	now := time.Now().UTC()
	sess, err := c.Sessions.EndSession(ctx, sessionID, now)
	if err != nil {
		return nil, err
	}
	if err := c.Presence.Remove(ctx, sess.ID, sess.CourseID); err != nil {
		return nil, err
	}
	return sess, nil
}
