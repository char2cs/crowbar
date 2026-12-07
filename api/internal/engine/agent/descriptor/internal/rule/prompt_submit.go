package rule

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkPromptSubmit(d *spec.Descriptor) error {
	ps := d.Presentation.PromptSubmit
	if ps == nil {
		return nil
	}
	if ps.Strategy != spec.DeliveryRestartTUI {
		return invalid(d.ID,
			"presentation.prompt_submit has unsupported strategy %q", ps.Strategy)
	}
	if d.Session.Resume == nil {
		return invalid(d.ID, "presentation.prompt_submit requires session.resume")
	}
	if err := checkPromptSteps(d.ID, "fresh", ps.Fresh); err != nil {
		return err
	}
	if err := checkPromptSteps(d.ID, "resume", ps.Resume); err != nil {
		return err
	}
	if err := checkLeadingSigils(d.ID, ps.LeadingSigils); err != nil {
		return err
	}
	return checkPromptType(d.ID, ps.Type)
}

func checkPromptType(
	id string,
	typing *spec.PromptTypeSpec,
) error {
	if typing == nil {
		return nil
	}
	if typing.Input != spec.InputPaste {
		return invalid(id, "presentation.prompt_submit.type.input %q is not a known input mode", typing.Input)
	}
	for _, moment := range typing.AcceptsDuring {
		if moment != spec.DuringTurn && moment != spec.DuringCompaction {
			return invalid(id, "presentation.prompt_submit.type.accepts_during %q is not a known moment", moment)
		}
	}
	if typing.Submit == "" {
		return invalid(id, "presentation.prompt_submit.type.submit is required")
	}
	if typing.Composer.RowPrefix == "" {
		return invalid(id, "presentation.prompt_submit.type.composer.row_prefix is required")
	}
	if g := typing.Composer.Ghost; g != "" && g != spec.GhostFaint {
		return invalid(id, "presentation.prompt_submit.type.composer.ghost %q is not a known ghost style", g)
	}
	if slices.Contains(typing.SkipPrefixes, "") {
		return invalid(id, "presentation.prompt_submit.type.skip_prefixes holds an empty entry")
	}
	if slices.Contains(typing.SkipSuffixes, "") {
		return invalid(id, "presentation.prompt_submit.type.skip_suffixes holds an empty entry")
	}
	return nil
}

func checkLeadingSigils(
	id string,
	sigils *spec.LeadingSigilsSpec,
) error {
	if sigils == nil {
		return nil
	}
	if len(sigils.Chars) == 0 {
		return invalid(id, "presentation.prompt_submit.leading_sigils.chars is empty")
	}
	if slices.Contains(sigils.Chars, "") {
		return invalid(id, "presentation.prompt_submit.leading_sigils.chars holds an empty entry")
	}
	if sigils.Escape == "" {
		return invalid(id, "presentation.prompt_submit.leading_sigils.escape is required")
	}
	for _, char := range sigils.Chars {
		if strings.HasPrefix(sigils.Escape, char) {
			return invalid(id,
				"presentation.prompt_submit.leading_sigils.escape starts with the sigil %q it must hide", char)
		}
	}
	return nil
}

func checkPromptSteps(
	id string,
	name string,
	steps []spec.InjectStep,
) error {
	if len(steps) == 0 {
		return invalid(id, "presentation.prompt_submit.%s is empty", name)
	}
	messageCount := 0
	for _, step := range steps {
		if step.Verb != "pass_arg" {
			return invalid(id, "presentation.prompt_submit.%s may only pass argv", name)
		}
		messageCount += countMessagePlaceholders(step.Args)
	}
	if messageCount != 1 {
		return invalid(id, "presentation.prompt_submit.%s must place {message} exactly once", name)
	}
	return nil
}

func countMessagePlaceholders(args map[string]any) (total int) {
	for _, value := range args {
		total += strings.Count(spec.ArgString(value), "{message}")
	}
	return total
}
