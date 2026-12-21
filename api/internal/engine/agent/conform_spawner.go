package agent

import (
	"fmt"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type conformSpawner struct {
	descriptor *descriptor.Descriptor
}

func (s conformSpawner) SpawnPlan(
	templates template.Values,
	baseEnv []string,
	extra []descriptor.InjectStep,
) (
	plan *modelspawn.Plan,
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
