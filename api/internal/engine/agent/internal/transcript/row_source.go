package transcript

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type RowSource struct {
	RunnerID       string
	Provider       string
	SessionID      string
	Persists       string
	Channel        session.Channel
	Scope          string
	Prompt         RowPrompt
	Held           bool
	Command        func(text string) bool
	Answerable     bool
	CompactCommand string
	Manual         bool
	Live           RowUnrecorded
	EndsAtAction   bool
	OpensTurn      bool
}
