package delivery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type SpawnInput struct {
	RunnerID      string
	Launch        *SessionLaunch
	FinalSteps    []spawn.Step
	Conversation  string
	Resuming      bool
	PromptMessage string
	MoveNote      string
	Selection     *selection.Chat
}
