package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type SpawnForkRequest struct {
	RunnerID      string
	ProviderID    string
	ThreadID      string
	SpaceID       string
	Site          SpawnPaths
	Argv          []string
	Env           []string
	PromptMessage string
	ArgvSelection model.Selection
	APISelection  model.Selection
	Resume        ResumeWatch
}
