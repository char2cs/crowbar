package spawnflow

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"
)

type SpawnPrepared struct {
	ThreadID      string
	ProviderID    string
	RunnerID      string
	Input         spawnstep.SpawnInput
	Pre           SpawnPreflight
	Site          spawnsite.SpawnPaths
	Descriptor    *descriptor.Descriptor
	Launch        delivery.SessionLaunch
	SessionSteps  []modelspawn.Step
	PromptMessage string
	Conversation  string
}
