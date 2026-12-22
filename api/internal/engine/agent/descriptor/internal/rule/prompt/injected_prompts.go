package prompt

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
)

func CheckInjectedPrompts(d *spec.Descriptor) error {
	for i, p := range d.InjectedPrompts {
		if err := checkInjectedPrompt(d.ID, i, p); err != nil {
			return err
		}
	}
	return nil
}

func checkInjectedPrompt(
	id string,
	i int,
	p task.InjectedPromptSpec,
) error {
	if err := checkOpening(id, i, p); err != nil {
		return err
	}
	if p.TaskID != nil && len(p.Items) > 0 {
		return text.Invalid(id, "injected_prompts[%d]: name task_id or items, not both", i)
	}
	for j, item := range p.Items {
		if !item.Valid() {
			return text.Invalid(id, "injected_prompts[%d]: items[%d] must be a pattern with an id group", i, j)
		}
	}
	return checkInjectedKind(id, i, p)
}

func checkInjectedKind(
	id string,
	i int,
	p task.InjectedPromptSpec,
) error {
	if p.Kind == "" {
		return nil
	}
	if !task.KnownInjectedPromptKind(p.Kind) {
		return text.Invalid(id, "injected_prompts[%d]: unknown kind %q", i, p.Kind)
	}
	if p.Kind == task.InjectedPromptSubagentResult && p.ScopeID == nil {
		return text.Invalid(id, "injected_prompts[%d]: a subagent_result names its scope_id", i)
	}
	return nil
}

func checkOpening(
	id string,
	i int,
	p task.InjectedPromptSpec,
) error {
	if p.Match != nil && p.Needle != "" {
		return text.Invalid(id, "injected_prompts[%d]: name needle or match, not both", i)
	}
	if p.Match != nil && !p.Match.Anchored() {
		return text.Invalid(id, "injected_prompts[%d]: match must be a pattern anchored with ^", i)
	}
	if p.Match != nil {
		return nil
	}
	if strings.TrimSpace(p.Needle) == "" {
		return text.Invalid(id, "injected_prompts[%d]: name a needle or a match, not empty or whitespace", i)
	}
	if p.Needle != strings.TrimLeft(p.Needle, " \t\r\n") {
		return text.Invalid(id, "injected_prompts[%d]: needle must not start with whitespace", i)
	}
	return nil
}
