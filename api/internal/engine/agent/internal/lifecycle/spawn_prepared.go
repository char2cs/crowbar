package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnPrepared struct {
	ThreadID      string
	ProviderID    string
	RunnerID      string
	Input         SpawnInput
	Pre           SpawnPreflight
	Site          SpawnPaths
	Descriptor    *descriptor.Descriptor
	Launch        SpawnLaunch
	SessionSteps  []spawn.Step
	PromptMessage string
	Conversation  string
}
