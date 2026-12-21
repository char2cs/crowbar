package spawnstep

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type SpawnInput struct {
	RunnerID      string
	Launch        *delivery.SessionLaunch
	FinalSteps    []modelspawn.Step
	Conversation  string
	GapTurns      int
	Resuming      bool
	PromptMessage string
	MoveNote      string
	Selection     *selection.Selection
}
