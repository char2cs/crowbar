package conversation

import "time"

type Conversation struct {
	Provider, SessionID string
	State               State
	BoundAt             time.Time
	Cause               string
	RelayID             string
	MCPServers          []string
	Turned              bool
}

func (c Conversation) BindsSession(sessionID string) bool {
	return c.SessionID == sessionID && c.State == Bound
}

func (c Conversation) Resumable() bool {
	return c.State == Bound && c.Turned
}
