package ingest

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Source struct {
	RunnerID       string
	Provider       string
	SessionID      string
	Persists       string
	Channel        model.Channel
	Scope          string
	Prompt         Prompt
	Held           bool
	Command        func(text string) bool
	Answerable     bool
	CompactCommand string
	Manual         bool
	Live           Unrecorded
	EndsAtAction   bool
	OpensTurn      bool
}
