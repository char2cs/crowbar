package spawnflow

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
)

type SpawnForkRequest struct {
	RunnerID      string
	ProviderID    string
	ThreadID      string
	SpaceID       string
	Site          spawnsite.SpawnPaths
	Argv          []string
	Env           []string
	PromptMessage string
	ArgvSelection selection.Selection
	APISelection  selection.Selection
	Resume        runlive.ResumeWatch
}
