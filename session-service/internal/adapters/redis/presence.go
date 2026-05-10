package redisadapter

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/aquilia/education-sessions/session-service/internal/domain"
	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

const zSetGlobal = "session:active:z"

func zCourse(courseID uuid.UUID) string {
	return fmt.Sprintf("session:active:z:%s", courseID.String())
}

type Presence struct {
	rdb *redis.Client
}

func NewPresence(rdb *redis.Client) *Presence {
	return &Presence{rdb: rdb}
}

var _ ports.Presence = (*Presence)(nil)

func scoreNow() float64 {
	return float64(time.Now().UnixMilli())
}

func (p *Presence) Register(ctx context.Context, s *domain.Session, _ time.Duration) error {
	sc := scoreNow()
	idStr := s.ID.String()
	pipe := p.rdb.Pipeline()
	pipe.ZAdd(ctx, zSetGlobal, redis.Z{Score: sc, Member: idStr})
	pipe.ZAdd(ctx, zCourse(s.CourseID), redis.Z{Score: sc, Member: idStr})
	_, err := pipe.Exec(ctx)
	return err
}

func (p *Presence) Refresh(ctx context.Context, sessionID, courseID uuid.UUID, _ time.Duration) error {
	sc := scoreNow()
	idStr := sessionID.String()
	pipe := p.rdb.Pipeline()
	pipe.ZAdd(ctx, zSetGlobal, redis.Z{Score: sc, Member: idStr})
	pipe.ZAdd(ctx, zCourse(courseID), redis.Z{Score: sc, Member: idStr})
	_, err := pipe.Exec(ctx)
	return err
}

func (p *Presence) Remove(ctx context.Context, sessionID, courseID uuid.UUID) error {
	idStr := sessionID.String()
	pipe := p.rdb.Pipeline()
	pipe.ZRem(ctx, zSetGlobal, idStr)
	pipe.ZRem(ctx, zCourse(courseID), idStr)
	_, err := pipe.Exec(ctx)
	return err
}

func (p *Presence) ListActiveSessionIDs(ctx context.Context, courseID *uuid.UUID, limit int32) ([]uuid.UUID, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	key := zSetGlobal
	if courseID != nil {
		key = zCourse(*courseID)
	}
	strs, err := p.rdb.ZRevRange(ctx, key, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, 0, len(strs))
	for _, s := range strs {
		id, err := uuid.Parse(s)
		if err != nil {
			continue
		}
		out = append(out, id)
	}
	return out, nil
}
