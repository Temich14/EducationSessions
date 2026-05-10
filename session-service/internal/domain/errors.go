package domain

import "errors"

var (
	ErrNotFound              = errors.New("session not found")
	ErrInvalidArgument       = errors.New("invalid argument")
	ErrSessionNotActive      = errors.New("session is not active")
	ErrLaunchTypeUnsupported = errors.New("unsupported launch type")
)
