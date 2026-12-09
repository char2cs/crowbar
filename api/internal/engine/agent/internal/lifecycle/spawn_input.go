package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnInput struct {
	RunnerID      string
	Launch        *SpawnLaunch
	FinalSteps    []spawn.Step
	Conversation  string
	GapTurns      int
	Resuming      bool
	PromptMessage string
	MoveNote      string
	Selection     *model.Selection
}
