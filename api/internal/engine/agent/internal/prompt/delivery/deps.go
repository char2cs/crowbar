package delivery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/restart"
)

type Deps struct {
	Launches  *launch.Planner
	Restarter *restart.Restarter
	Handoff   *Handoff
	Plans     capability.Plans
	Args      capability.SessionArgs
}
