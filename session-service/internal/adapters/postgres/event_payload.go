package postgres

import (
	"encoding/json"
	"time"

	"github.com/aquilia/education-sessions/session-service/internal/domain"
)

type sessionPayload struct {
	ID         string     `json:"id"`
	RequestID  string     `json:"request_id"`
	UserID     string     `json:"user_id"`
	CourseID   string     `json:"course_id"`
	ResourceID *string    `json:"resource_id,omitempty"`
	LaunchType string     `json:"launch_type"`
	Status     string     `json:"status"`
	StartedAt  time.Time  `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type envelope struct {
	EventType string          `json:"event_type"`
	OccurredAt time.Time      `json:"occurred_at"`
	Session    sessionPayload `json:"session"`
}

func marshalEnvelope(eventType string, s *domain.Session) ([]byte, error) {
	var resID *string
	if s.ResourceID != nil {
		x := s.ResourceID.String()
		resID = &x
	}
	env := envelope{
		EventType: eventType,
		OccurredAt: time.Now().UTC(),
		Session: sessionPayload{
			ID:         s.ID.String(),
			RequestID:  s.RequestID,
			UserID:     s.UserID.String(),
			CourseID:   s.CourseID.String(),
			ResourceID: resID,
			LaunchType: s.LaunchType.String(),
			Status:     s.Status.String(),
			StartedAt:  s.StartedAt.UTC(),
			EndedAt:    cloneTimePtr(s.EndedAt),
			CreatedAt:  s.CreatedAt.UTC(),
			UpdatedAt:  s.UpdatedAt.UTC(),
		},
	}
	return json.Marshal(env)
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
