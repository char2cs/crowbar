package conform

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type SpawnPlanner interface {
	SpawnPlan(
		templates model.TemplateCtx,
		baseEnv []string,
		extra []spec.InjectStep,
	) (*model.SpawnPlan, error)
}
