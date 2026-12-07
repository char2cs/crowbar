package transcript

import (
	"time"
)

type Conversation struct {
	Provider, SessionID string
	State               ConversationState
	BoundAt             time.Time
	Cause               string
	RelayID             string
	MCPServers          []string
	Turned              bool
}
