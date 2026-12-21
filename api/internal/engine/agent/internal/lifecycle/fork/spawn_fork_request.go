package fork

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type SpawnForkRequest struct {
	RunnerID      string
	ProviderID    string
	ThreadID      string
	SpaceID       string
	Site          render.SpawnPaths
	Argv          []string
	Env           []string
	PromptMessage string
	ArgvSelection selection.Selection
	APISelection  selection.Selection
	Resume        live.ResumeWatch
}
