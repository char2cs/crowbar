package carry

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/control"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
)

type Deps struct {
	Launches  live.Launches
	Runners   live.Runners
	API       control.API
	Spawner   control.Spawner
	Recorder  *entry.Recorder
	Settler   *settle.Settler
	Displacer *Displacer
}
