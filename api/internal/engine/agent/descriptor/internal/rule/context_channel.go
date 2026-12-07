package rule

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkContextChannel(d *spec.Descriptor) error {
	for i, step := range d.Inject {
		if err := checkInjectStep(d.ID, i, step); err != nil {
			return err
		}
	}
	if d.Runtime.Transport != "api" || len(d.Events["prompt"].Fresh) == 0 {
		return nil
	}
	if carriesContext(d) {
		return nil
	}
	return invalid(d.ID, "no step hands a new session {context}: set it in prompt.fresh, or declare "+
		"inject: [{at: context, prompt_lead: \"{context}\"}] to lead the session's first prompt with it")
}

func carriesContext(d *spec.Descriptor) bool {
	if len(d.ContextInject) > 0 {
		return true
	}
	if slices.ContainsFunc(d.Events["prompt"].Fresh, func(step spec.CallStep) bool {
		return mentions(step.Send, "{context}")
	}) {
		return true
	}
	return slices.ContainsFunc(d.Inject, leadsContext)
}

func leadsContext(step spec.InjectSpec) bool {
	if step.At != "context" {
		return false
	}
	return step.Call != "" || step.PromptLead != ""
}

func checkInjectStep(
	id string,
	i int,
	step spec.InjectSpec,
) error {
	if step.PromptLead == "" {
		return nil
	}
	if step.At != "context" {
		return invalid(id, "inject[%d].prompt_lead is only for at: context, not %q", i, step.At)
	}
	if bindsSession(step) {
		return invalid(id, "inject[%d] sets prompt_lead and a call: pick one", i)
	}
	if !mentions(step.PromptLead, "{context}") {
		return invalid(id, "inject[%d].prompt_lead never names {context}", i)
	}
	return nil
}

func bindsSession(step spec.InjectSpec) bool {
	if step.Call != "" || len(step.Send) > 0 {
		return true
	}
	return len(step.Steps) > 0
}
