package dispatch

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type descriptorPlans struct {
	fresh    func(*descriptor.Descriptor) ([]modelspawn.Step, bool)
	resume   func(*descriptor.Descriptor) ([]modelspawn.Step, bool)
	resumeAt func(*descriptor.Descriptor) (string, bool)
	assign   func(*descriptor.Descriptor) (string, bool)
	pins     func(*descriptor.Descriptor) bool
	restart  func(*descriptor.Descriptor, discovery.Selection, discovery.Selection) bool
	dialog   func(*descriptor.Descriptor, string) (provider.TerminalPrompt, bool)
}

func newDescriptorPlans() descriptorPlans {
	return descriptorPlans{
		fresh:    spawn.FreshPromptSteps,
		resume:   spawn.ResumePromptSteps,
		resumeAt: spawn.ResumeArg,
		assign:   spawn.SessionAssignArg,
		pins:     spawn.SessionPinsRelay,
		restart:  discovery.RestartRequired,
		dialog:   spawn.MatchTerminalPrompt,
	}
}

func (p descriptorPlans) FreshPromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
	bool,
) {
	return p.fresh(d)
}

func (p descriptorPlans) ResumePromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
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
	launched selection.Selection,
	desired selection.Selection,
) bool {
	return p.restart(d, discovery.Selection(launched), discovery.Selection(desired))
}

func (p descriptorPlans) DialogShowing(
	d *descriptor.Descriptor,
	screen string,
) bool {
	_, showing := p.dialog(d, screen)
	return showing
}
