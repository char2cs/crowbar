package thread

import "github.com/char2cs/crowbar/api/internal/engine/agent"

type SendRequest struct {
	Thread    string
	Text      string
	RequestID string
	RetryOf   string
	Provider  string
	Selection *agent.ChatSelection
}
