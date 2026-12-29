package prompt

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/coerce"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
)

const literalPadding = " \n"

func CheckPromptSubmit(d *spec.Descriptor) error {
	ps := d.Presentation.PromptSubmit
	if ps == nil {
		return nil
	}
	if ps.Strategy != prompt.DeliveryRestartTUI {
		return text.Invalid(d.ID,
			"presentation.prompt_submit has unsupported strategy %q", ps.Strategy)
	}
	if d.Session.Resume == nil {
		return text.Invalid(d.ID, "presentation.prompt_submit requires session.resume")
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
	typing *prompt.TypeSpec,
) error {
	if typing == nil {
		return nil
	}
	if typing.Input != prompt.InputPaste {
		return text.Invalid(id, "presentation.prompt_submit.type.input %q is not a known input mode", typing.Input)
	}
	for _, moment := range typing.AcceptsDuring {
		if moment != prompt.DuringTurn && moment != prompt.DuringCompaction {
			return text.Invalid(id, "presentation.prompt_submit.type.accepts_during %q is not a known moment", moment)
		}
	}
	if typing.Submit == "" {
		return text.Invalid(id, "presentation.prompt_submit.type.submit is required")
	}
	if typing.Composer.RowPrefix == "" {
		return text.Invalid(id, "presentation.prompt_submit.type.composer.row_prefix is required")
	}
	if g := typing.Composer.Ghost; g != "" && g != prompt.GhostFaint {
		return text.Invalid(id, "presentation.prompt_submit.type.composer.ghost %q is not a known ghost style", g)
	}
	if err := checkAtWork(id, typing.Composer.AtWork); err != nil {
		return err
	}
	if slices.Contains(typing.SkipPrefixes, "") {
		return text.Invalid(id, "presentation.prompt_submit.type.skip_prefixes holds an empty entry")
	}
	if slices.Contains(typing.SkipSuffixes, "") {
		return text.Invalid(id, "presentation.prompt_submit.type.skip_suffixes holds an empty entry")
	}
	return checkLiteral(id, typing.Literal)
}

func checkAtWork(
	id string,
	atWork *prompt.AtWorkSpec,
) error {
	if atWork == nil {
		return nil
	}
	if atWork.Hint == "" && atWork.Activity == nil {
		return text.Invalid(id, "presentation.prompt_submit.type.composer.at_work needs a hint or an activity")
	}
	if atWork.Hint != "" && strings.TrimSpace(atWork.Hint) == "" {
		return text.Invalid(id, "presentation.prompt_submit.type.composer.at_work.hint is blank")
	}
	separator := atWork.Separator
	misplaced := atWork.Hint == "" || strings.Contains(atWork.Hint, separator)
	if separator != "" && misplaced {
		return text.Invalid(id,
			"presentation.prompt_submit.type.composer.at_work.separator %q must stand beside a hint and not inside it", separator)
	}
	if atWork.Activity != nil && !atWork.Activity.Anchored() {
		return text.Invalid(id, "presentation.prompt_submit.type.composer.at_work.activity must start with ^")
	}
	return nil
}

func checkLiteral(
	id string,
	literal []prompt.LiteralSpec,
) error {
	for _, rule := range literal {
		if rule.Match == nil {
			return text.Invalid(id, "presentation.prompt_submit.type.literal.match is required")
		}
		if strings.Trim(rule.Before+rule.After, literalPadding) != "" {
			return text.Invalid(id, "presentation.prompt_submit.type.literal may only add spaces and newlines")
		}
	}
	return nil
}

func checkLeadingSigils(
	id string,
	sigils *prompt.LeadingSigilsSpec,
) error {
	if sigils == nil {
		return nil
	}
	if len(sigils.Chars) == 0 {
		return text.Invalid(id, "presentation.prompt_submit.leading_sigils.chars is empty")
	}
	if slices.Contains(sigils.Chars, "") {
		return text.Invalid(id, "presentation.prompt_submit.leading_sigils.chars holds an empty entry")
	}
	if sigils.Escape == "" {
		return text.Invalid(id, "presentation.prompt_submit.leading_sigils.escape is required")
	}
	for _, char := range sigils.Chars {
		if strings.HasPrefix(sigils.Escape, char) {
			return text.Invalid(id,
				"presentation.prompt_submit.leading_sigils.escape starts with the sigil %q it must hide", char)
		}
	}
	return nil
}

func checkPromptSteps(
	id string,
	name string,
	steps []inject.Step,
) error {
	if len(steps) == 0 {
		return text.Invalid(id, "presentation.prompt_submit.%s is empty", name)
	}
	messageCount := 0
	for _, step := range steps {
		if step.Verb != "pass_arg" {
			return text.Invalid(id, "presentation.prompt_submit.%s may only pass argv", name)
		}
		messageCount += countMessagePlaceholders(step.Args)
	}
	if messageCount != 1 {
		return text.Invalid(id, "presentation.prompt_submit.%s must place {message} exactly once", name)
	}
	return nil
}

func countMessagePlaceholders(args map[string]any) (total int) {
	for _, value := range args {
		total += strings.Count(coerce.ArgString(value), "{message}")
	}
	return total
}
