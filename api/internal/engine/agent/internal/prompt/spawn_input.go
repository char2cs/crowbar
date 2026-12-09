package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type SpawnInput struct {
	RunnerID      string
	Launch        *SessionLaunch
	FinalSteps    []model.SpawnStep
	Conversation  string
	Resuming      bool
	PromptMessage string
	MoveNote      string
	Selection     *model.ChatSelection
}
