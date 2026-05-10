package workers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type SessionExpiration struct {
	Sessions ports.SessionRepository
	Presence ports.Presence
	Idle     time.Duration
	Batch    int32
	Interval time.Duration
	Logger   *zap.Logger
}

func (w *SessionExpiration) Run(ctx context.Context) {
	if w.Batch <= 0 {
		w.Batch = 50
	}
	if w.Interval <= 0 {
		w.Interval = 5 * time.Second
	}
	t := time.NewTicker(w.Interval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.tick(ctx)
		}
	}
}

func (w *SessionExpiration) tick(ctx context.Context) {
	cutoff := time.Now().UTC().Add(-w.Idle)
	stale, err := w.Sessions.ListStaleActive(ctx, cutoff, w.Batch)
	if err != nil {
		w.Logger.Error("list stale sessions failed", zap.Error(err))
		return
	}
	now := time.Now().UTC()
	for _, s := range stale {
		sess, err := w.Sessions.ExpireSession(ctx, s.ID, now)
		if err != nil {
			w.Logger.Warn("expire session skipped", zap.String("session_id", s.ID.String()), zap.Error(err))
			continue
		}
		if err := w.Presence.Remove(ctx, sess.ID, sess.CourseID); err != nil {
			w.Logger.Warn("presence remove after expire failed", zap.Error(err))
		}
	}
}
