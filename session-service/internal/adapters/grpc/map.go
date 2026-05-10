package grpcadapter

import (
	"strings"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	sessionv1 "github.com/aquilia/education-sessions/session-service/gen/proto/session/v1"
	"github.com/aquilia/education-sessions/session-service/internal/domain"
)

func domainToProto(s *domain.Session) *sessionv1.Session {
	out := &sessionv1.Session{
		Id:         s.ID.String(),
		RequestId:  s.RequestID,
		UserId:     s.UserID.String(),
		CourseId:   s.CourseID.String(),
		LaunchType: domainLaunchToProto(s.LaunchType),
		Status:     domainStatusToProto(s.Status),
		StartedAt:  timestamppb.New(s.StartedAt.UTC()),
		CreatedAt:  timestamppb.New(s.CreatedAt.UTC()),
		UpdatedAt:  timestamppb.New(s.UpdatedAt.UTC()),
	}
	if s.ResourceID != nil {
		r := s.ResourceID.String()
		out.ResourceId = &r
	}
	if s.EndedAt != nil {
		out.EndedAt = timestamppb.New(s.EndedAt.UTC())
	}
	return out
}

func domainLaunchToProto(l domain.LaunchType) sessionv1.LaunchType {
	switch l {
	case domain.LaunchInternal:
		return sessionv1.LaunchType_LAUNCH_TYPE_INTERNAL
	case domain.LaunchLTI:
		return sessionv1.LaunchType_LAUNCH_TYPE_LTI
	case domain.LaunchAPI:
		return sessionv1.LaunchType_LAUNCH_TYPE_API
	default:
		return sessionv1.LaunchType_LAUNCH_TYPE_UNSPECIFIED
	}
}

func protoLaunchToDomain(l sessionv1.LaunchType) (domain.LaunchType, bool) {
	switch l {
	case sessionv1.LaunchType_LAUNCH_TYPE_INTERNAL:
		return domain.LaunchInternal, true
	case sessionv1.LaunchType_LAUNCH_TYPE_LTI:
		return domain.LaunchLTI, true
	case sessionv1.LaunchType_LAUNCH_TYPE_API:
		return domain.LaunchAPI, true
	default:
		return "", false
	}
}

func domainStatusToProto(s domain.SessionStatus) sessionv1.SessionStatus {
	switch s {
	case domain.StatusActive:
		return sessionv1.SessionStatus_SESSION_STATUS_ACTIVE
	case domain.StatusEnded:
		return sessionv1.SessionStatus_SESSION_STATUS_ENDED
	case domain.StatusExpired:
		return sessionv1.SessionStatus_SESSION_STATUS_EXPIRED
	default:
		return sessionv1.SessionStatus_SESSION_STATUS_UNSPECIFIED
	}
}

func parseUUIDField(_ string, s string) (uuid.UUID, error) {
	if strings.TrimSpace(s) == "" {
		return uuid.Nil, domain.ErrInvalidArgument
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, domain.ErrInvalidArgument
	}
	return id, nil
}
