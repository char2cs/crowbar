package fork

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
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
	ArgvSelection model.Selection
	APISelection  model.Selection
	Resume        live.ResumeWatch
}
