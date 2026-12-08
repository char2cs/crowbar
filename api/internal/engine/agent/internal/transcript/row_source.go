package transcript

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type RowSource struct {
	RunnerID       string
	Provider       string
	SessionID      string
	Persists       string
	Channel        model.Channel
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
