package prepare

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnPrepared struct {
	ThreadID      string
	ProviderID    string
	RunnerID      string
	Input         launch.SpawnInput
	Pre           SpawnPreflight
	Site          spawnsite.SpawnPaths
	Descriptor    *spawn.AliasDescriptor
	Launch        launch.SpawnLaunch
	SessionSteps  []spawn.Step
	PromptMessage string
	Conversation  string
}
