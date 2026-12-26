package flow

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
)

type ForkRequest struct {
	RunnerID      string
	ProviderID    string
	ThreadID      string
	SpaceID       string
	Site          environment.Paths
	Argv          []string
	Env           []string
	PromptMessage string
	ArgvSelection selection.Selection
	APISelection  selection.Selection
	Resume        runnerexit.ResumeWatch
}
