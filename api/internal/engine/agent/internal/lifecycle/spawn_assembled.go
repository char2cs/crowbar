package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type SpawnAssembled struct {
	Selection  model.Selection
	Staged     *model.Selection
	Template   model.TemplateCtx
	AttachArgv []string
	Plan       *model.SpawnPlan
}
