package launch

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type selectionPlan struct {
	resolver permission.SelectionResolver
}

func (s selectionPlan) Steps(
	d *descriptor.Descriptor,
	selection modelselection.Selection,
) []spawn.Step {
	return injectSteps(discovery.Steps(d, discovery.Selection(selection)))
}

func (s selectionPlan) APISteps(
	d *descriptor.Descriptor,
	selection modelselection.Selection,
) []spawn.Step {
	return injectSteps(discovery.APISteps(d, discovery.Selection(selection)))
}

func (s selectionPlan) Resolve(
	d *descriptor.Descriptor,
	selection modelselection.Selection,
) modelselection.Selection {
	return s.resolver.Resolve(d, selection)
}

func injectSteps(
	injected []descriptor.InjectStep,
) (
	steps []spawn.Step,
) {
	steps = make([]spawn.Step, len(injected))
	for index, step := range injected {
		steps[index] = spawn.Step{Verb: step.Verb, Args: step.Args}
	}
	return steps
}
