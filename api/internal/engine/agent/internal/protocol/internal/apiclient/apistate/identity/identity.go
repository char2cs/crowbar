package identity

type Identity interface {
	SessionID() string
	Established(values map[string]string) (
		out map[string]string,
		already bool,
	)
	MarkEstablished(sessionID string)
}
