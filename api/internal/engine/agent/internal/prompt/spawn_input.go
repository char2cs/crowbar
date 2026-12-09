package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnInput struct {
	RunnerID      string
	Launch        *SessionLaunch
	FinalSteps    []spawn.Step
	Conversation  string
	Resuming      bool
	PromptMessage string
	MoveNote      string
	Selection     *domain.ChatSelection
}
