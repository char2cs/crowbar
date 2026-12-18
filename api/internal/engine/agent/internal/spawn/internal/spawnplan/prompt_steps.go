package spawnplan

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
)

func FreshPromptSteps(
	d *descriptor.Descriptor,
) (
	steps []runstep.Step,
	ok bool,
) {
	if !submitsPrompts(d) {
		return nil, false
	}
	return clonedFreshSteps(d), true
}

func ResumePromptSteps(
	d *descriptor.Descriptor,
) (
	steps []runstep.Step,
	ok bool,
) {
	if !submitsPrompts(d) {
		return nil, false
	}
	return clonedResumeSteps(d), true
}

func submitsPrompts(
	d *descriptor.Descriptor,
) bool {
	return d != nil && d.Presentation.PromptSubmit != nil
}
