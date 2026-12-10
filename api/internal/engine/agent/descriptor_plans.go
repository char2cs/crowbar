package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type descriptorPlans struct {
	fresh    func(*descriptor.Descriptor) ([]model.SpawnStep, bool)
	resume   func(*descriptor.Descriptor) ([]model.SpawnStep, bool)
	resumeAt func(*descriptor.Descriptor) (string, bool)
	assign   func(*descriptor.Descriptor) (string, bool)
	pins     func(*descriptor.Descriptor) bool
	restart  func(*descriptor.Descriptor, discovery.Selection, discovery.Selection) bool
}

func newDescriptorPlans() descriptorPlans {
	return descriptorPlans{
		fresh:    spawn.FreshPromptSteps,
		resume:   spawn.ResumePromptSteps,
		resumeAt: spawn.ResumeArg,
		assign:   spawn.SessionAssignArg,
		pins:     spawn.SessionPinsRelay,
		restart:  discovery.RestartRequired,
	}
}

func (p descriptorPlans) FreshPromptSteps(
	d *descriptor.Descriptor,
) (
	[]model.SpawnStep,
	bool,
) {
	return p.fresh(d)
}

func (p descriptorPlans) ResumePromptSteps(
	d *descriptor.Descriptor,
) (
	[]model.SpawnStep,
	bool,
) {
	return p.resume(d)
}

func (p descriptorPlans) ResumeArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return p.resumeAt(d)
}

func (p descriptorPlans) SessionAssignArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return p.assign(d)
}

func (p descriptorPlans) SessionPinsRelay(
	d *descriptor.Descriptor,
) bool {
	return p.pins(d)
}

func (p descriptorPlans) RestartRequired(
	d *descriptor.Descriptor,
	launched model.Selection,
	desired model.Selection,
) bool {
	return p.restart(d, discovery.Selection(launched), discovery.Selection(desired))
}
