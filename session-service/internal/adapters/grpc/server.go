package grpcadapter

import (
	"context"

	"github.com/google/uuid"

	sessionv1 "github.com/aquilia/education-sessions/session-service/gen/proto/session/v1"
	"github.com/aquilia/education-sessions/session-service/internal/application/command"
	"github.com/aquilia/education-sessions/session-service/internal/application/query"
	"github.com/aquilia/education-sessions/session-service/internal/domain"
	"github.com/aquilia/education-sessions/session-service/internal/ports"
)

type SessionService struct {
	sessionv1.UnimplementedSessionServiceServer
	cmd *command.Commands
	qry *query.Queries
}

func NewSessionService(cmd *command.Commands, qry *query.Queries) *SessionService {
	return &SessionService{cmd: cmd, qry: qry}
}

func (s *SessionService) CreateSession(ctx context.Context, in *sessionv1.CreateSessionRequest) (*sessionv1.CreateSessionResponse, error) {
	if in.GetRequestId() == "" || in.GetUserId() == "" || in.GetCourseId() == "" {
		return nil, mapErr(domain.ErrInvalidArgument)
	}
	lt, ok := protoLaunchToDomain(in.GetLaunchType())
	if !ok {
		return nil, mapErr(domain.ErrLaunchTypeUnsupported)
	}
	userID, err := parseUUIDField("user_id", in.GetUserId())
	if err != nil {
		return nil, mapErr(err)
	}
	courseID, err := parseUUIDField("course_id", in.GetCourseId())
	if err != nil {
		return nil, mapErr(err)
	}
	var resID *uuid.UUID
	if in.ResourceId != nil && *in.ResourceId != "" {
		id, err := uuid.Parse(*in.ResourceId)
		if err != nil {
			return nil, mapErr(domain.ErrInvalidArgument)
		}
		resID = &id
	}
	sess, err := s.cmd.CreateSession(ctx, ports.CreateSessionParams{
		RequestID:  in.GetRequestId(),
		UserID:     userID,
		CourseID:   courseID,
		ResourceID: resID,
		LaunchType: lt,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return &sessionv1.CreateSessionResponse{Session: domainToProto(sess)}, nil
}

func (s *SessionService) GetSession(ctx context.Context, in *sessionv1.GetSessionRequest) (*sessionv1.GetSessionResponse, error) {
	id, err := parseUUIDField("id", in.GetId())
	if err != nil {
		return nil, mapErr(err)
	}
	sess, err := s.qry.GetSession(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return &sessionv1.GetSessionResponse{Session: domainToProto(sess)}, nil
}

func (s *SessionService) Heartbeat(ctx context.Context, in *sessionv1.HeartbeatRequest) (*sessionv1.HeartbeatResponse, error) {
	id, err := parseUUIDField("session_id", in.GetSessionId())
	if err != nil {
		return nil, mapErr(err)
	}
	sess, err := s.cmd.Heartbeat(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return &sessionv1.HeartbeatResponse{Session: domainToProto(sess)}, nil
}

func (s *SessionService) EndSession(ctx context.Context, in *sessionv1.EndSessionRequest) (*sessionv1.EndSessionResponse, error) {
	id, err := parseUUIDField("session_id", in.GetSessionId())
	if err != nil {
		return nil, mapErr(err)
	}
	sess, err := s.cmd.EndSession(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return &sessionv1.EndSessionResponse{
		Session:          domainToProto(sess),
		DurationSeconds: sess.DurationSeconds(),
	}, nil
}

func (s *SessionService) ListActiveSessions(ctx context.Context, in *sessionv1.ListActiveSessionsRequest) (*sessionv1.ListActiveSessionsResponse, error) {
	var courseID *uuid.UUID
	if in.CourseId != nil && *in.CourseId != "" {
		id, err := uuid.Parse(*in.CourseId)
		if err != nil {
			return nil, mapErr(domain.ErrInvalidArgument)
		}
		courseID = &id
	}
	page := in.GetPageSize()
	if page <= 0 {
		page = 50
	}
	list, err := s.qry.ListActiveSessions(ctx, courseID, page)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*sessionv1.Session, 0, len(list))
	for i := range list {
		out = append(out, domainToProto(&list[i]))
	}
	return &sessionv1.ListActiveSessionsResponse{
		Sessions:      out,
		NextPageToken: "",
	}, nil
}
