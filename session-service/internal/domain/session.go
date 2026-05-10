package domain

import (
	"time"

	"github.com/google/uuid"
)

// Session models learner presence in the education platform (not auth, attempts, or grading).
type Session struct {
	ID         uuid.UUID
	RequestID  string
	UserID     uuid.UUID
	CourseID   uuid.UUID
	ResourceID *uuid.UUID
	LaunchType LaunchType
	Status     SessionStatus

	StartedAt time.Time
	EndedAt   *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (s *Session) DurationSeconds() int64 {
	if s.EndedAt == nil {
		return 0
	}
	sec := int64(s.EndedAt.Sub(s.StartedAt).Seconds())
	if sec < 0 {
		return 0
	}
	return sec
}
