package spawnflow

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type SpawnAssembled struct {
	Selection  selection.Selection
	Staged     *selection.Selection
	Template   template.Values
	AttachArgv []string
	Plan       *spawn.Plan
}
