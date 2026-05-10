package postgres

import (
	"github.com/aquilia/education-sessions/session-service/internal/adapters/postgres/pgconv"
	"github.com/aquilia/education-sessions/session-service/internal/adapters/postgres/sqlc"
	"github.com/aquilia/education-sessions/session-service/internal/domain"
)

func mapSession(row db.Session) *domain.Session {
	lt := domain.LaunchType(row.LaunchType)
	st := domain.SessionStatus(row.Status)
	return &domain.Session{
		ID:         pgconv.ToUUID(row.ID),
		RequestID:  row.RequestID,
		UserID:     pgconv.ToUUID(row.UserID),
		CourseID:   pgconv.ToUUID(row.CourseID),
		ResourceID: pgconv.ToUUIDPtr(row.ResourceID),
		LaunchType: lt,
		Status:     st,
		StartedAt:  pgconv.ToTime(row.StartedAt),
		EndedAt:    pgconv.ToTimePtr(row.EndedAt),
		CreatedAt:  pgconv.ToTime(row.CreatedAt),
		UpdatedAt:  pgconv.ToTime(row.UpdatedAt),
	}
}
