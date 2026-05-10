package domain

type SessionStatus string

const (
	StatusActive   SessionStatus = "ACTIVE"
	StatusEnded    SessionStatus = "ENDED"
	StatusExpired  SessionStatus = "EXPIRED"
	StatusUnspecified SessionStatus = ""
)

func (s SessionStatus) String() string {
	return string(s)
}
