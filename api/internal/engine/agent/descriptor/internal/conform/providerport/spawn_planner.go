package providerport

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type SpawnPlanner interface {
	SpawnPlan(
		templates template.Values,
		baseEnv []string,
		extra []inject.Step,
	) (*spawn.Plan, error)
}
