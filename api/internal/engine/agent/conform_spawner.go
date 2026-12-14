package agent

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type conformSpawner struct {
	descriptor *descriptor.Descriptor
}

func (s conformSpawner) SpawnPlan(
	templates model.TemplateCtx,
	baseEnv []string,
	extra []descriptor.InjectStep,
) (
	plan *model.SpawnPlan,
	err error,
) {
	steps := make([]spawn.Step, len(extra))
	for index, step := range extra {
		steps[index] = spawn.Step(step)
	}
	plan, err = spawn.Plan(s.descriptor, templates, baseEnv, nil, steps)
	if err != nil {
		return nil, fmt.Errorf("agent: conform spawn plan: %w", err)
	}
	return plan, nil
}
