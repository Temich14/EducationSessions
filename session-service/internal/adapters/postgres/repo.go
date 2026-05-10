package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aquilia/education-sessions/session-service/internal/adapters/postgres/pgconv"
	"github.com/aquilia/education-sessions/session-service/internal/adapters/postgres/sqlc"
	"github.com/aquilia/education-sessions/session-service/internal/domain"
	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type SessionRepository struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool: pool, q: db.New(pool)}
}

var _ ports.SessionRepository = (*SessionRepository)(nil)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *SessionRepository) CreateSession(ctx context.Context, p ports.CreateSessionParams) (*domain.Session, bool, error) {
	id := uuid.New()
	now := time.Now().UTC()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.q.WithTx(tx)

	row, err := qtx.InsertSession(ctx, db.InsertSessionParams{
		ID:         pgconv.UUID(id),
		RequestID:  p.RequestID,
		UserID:     pgconv.UUID(p.UserID),
		CourseID:   pgconv.UUID(p.CourseID),
		ResourceID: pgconv.UUIDPtr(p.ResourceID),
		LaunchType: p.LaunchType.String(),
		Status:     domain.StatusActive.String(),
		StartedAt:  pgconv.TimeUTC(now),
		EndedAt:    pgtype.Timestamptz{Valid: false},
		CreatedAt:  pgconv.TimeUTC(now),
		UpdatedAt:  pgconv.TimeUTC(now),
	})
	if err != nil {
		if isUniqueViolation(err) {
			existing, err2 := r.q.GetSessionByRequestID(ctx, p.RequestID)
			if err2 != nil {
				return nil, false, err2
			}
			return mapSession(existing), true, nil
		}
		return nil, false, err
	}

	sess := mapSession(row)
	payload, err := marshalEnvelope(domain.EventSessionCreated, sess)
	if err != nil {
		return nil, false, err
	}

	_, err = qtx.InsertOutbox(ctx, db.InsertOutboxParams{
		AggregateID: pgconv.UUID(sess.ID),
		EventType:   domain.EventSessionCreated,
		Payload:     payload,
		CreatedAt:   pgconv.TimeUTC(now),
	})
	if err != nil {
		return nil, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, err
	}
	return sess, false, nil
}

func (r *SessionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Session, error) {
	row, err := r.q.GetSessionByID(ctx, pgconv.UUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	s := mapSession(row)
	return s, nil
}

func (r *SessionRepository) Heartbeat(ctx context.Context, id uuid.UUID, at time.Time) (*domain.Session, error) {
	row, err := r.q.TouchSessionHeartbeat(ctx, db.TouchSessionHeartbeatParams{
		ID:        pgconv.UUID(id),
		UpdatedAt: pgconv.TimeUTC(at),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSessionNotActive
		}
		return nil, err
	}
	return mapSession(row), nil
}

func (r *SessionRepository) EndSession(ctx context.Context, id uuid.UUID, at time.Time) (*domain.Session, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.q.WithTx(tx)

	row, err := qtx.EndSession(ctx, db.EndSessionParams{
		ID:        pgconv.UUID(id),
		Status:    domain.StatusEnded.String(),
		EndedAt:   pgconv.TimeUTC(at),
		UpdatedAt: pgconv.TimeUTC(at),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSessionNotActive
		}
		return nil, err
	}
	sess := mapSession(row)

	payload, err := marshalEnvelope(domain.EventSessionEnded, sess)
	if err != nil {
		return nil, err
	}

	_, err = qtx.InsertOutbox(ctx, db.InsertOutboxParams{
		AggregateID: pgconv.UUID(sess.ID),
		EventType:   domain.EventSessionEnded,
		Payload:     payload,
		CreatedAt:   pgconv.TimeUTC(at),
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return sess, nil
}

func (r *SessionRepository) ListStaleActive(ctx context.Context, idleBefore time.Time, limit int32) ([]domain.Session, error) {
	rows, err := r.q.ListStaleActiveSessions(ctx, db.ListStaleActiveSessionsParams{
		UpdatedAt: pgconv.TimeUTC(idleBefore),
		Limit:     limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, 0, len(rows))
	for i := range rows {
		out = append(out, *mapSession(rows[i]))
	}
	return out, nil
}

func (r *SessionRepository) ExpireSession(ctx context.Context, id uuid.UUID, at time.Time) (*domain.Session, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.q.WithTx(tx)

	row, err := qtx.ExpireSession(ctx, db.ExpireSessionParams{
		ID:        pgconv.UUID(id),
		Status:    domain.StatusExpired.String(),
		EndedAt:   pgconv.TimeUTC(at),
		UpdatedAt: pgconv.TimeUTC(at),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSessionNotActive
		}
		return nil, err
	}
	sess := mapSession(row)

	payload, err := marshalEnvelope(domain.EventSessionExpired, sess)
	if err != nil {
		return nil, err
	}

	_, err = qtx.InsertOutbox(ctx, db.InsertOutboxParams{
		AggregateID: pgconv.UUID(sess.ID),
		EventType:   domain.EventSessionExpired,
		Payload:     payload,
		CreatedAt:   pgconv.TimeUTC(at),
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return sess, nil
}
