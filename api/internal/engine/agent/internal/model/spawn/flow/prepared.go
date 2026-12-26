package flow

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
)

type Prepared struct {
	ThreadID      string
	ProviderID    string
	RunnerID      string
	Input         step.Input
	Pre           Preflight
	Site          environment.Paths
	Descriptor    *descriptor.Descriptor
	Launch        delivery.SessionLaunch
	SessionSteps  []modelspawn.Step
	PromptMessage string
	Conversation  string
}
