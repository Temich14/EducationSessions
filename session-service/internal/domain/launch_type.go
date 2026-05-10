package domain

// LaunchType describes how the learner entered the session (extensible at API/domain level).
type LaunchType string

const (
	LaunchInternal LaunchType = "INTERNAL"
	LaunchLTI      LaunchType = "LTI"
	LaunchAPI      LaunchType = "API"
)

func (t LaunchType) String() string {
	return string(t)
}
