package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkTerminalPrompts(d *spec.Descriptor) error {
	for i, p := range d.TerminalPrompts {
		if !hasContent(p.Needle) {
			return invalid(d.ID, "terminal_prompts[%d]: needle must contain letters or digits", i)
		}
		if err := checkPromptKind(d.ID, i, p.Kind); err != nil {
			return err
		}
		if err := checkAnswers(d.ID, i, p); err != nil {
			return err
		}
	}
	return nil
}

func checkPromptKind(
	id string,
	i int,
	kind string,
) error {
	if kind == "" {
		return nil
	}
	if !spec.KnownTerminalPromptKind(kind) {
		return invalid(id, "terminal_prompts[%d]: unknown kind %q", i, kind)
	}
	return nil
}

func checkAnswers(
	providerID string,
	prompt int,
	p spec.TerminalPromptSpec,
) error {
	seen := make(map[string]struct{}, len(p.Answers))
	for j, a := range p.Answers {
		if answerIncomplete(a) {
			return invalid(providerID, "terminal_prompts[%d].answers[%d]: id, label and keys are required", prompt, j)
		}
		if a.Option != "" && optionUnnavigable(p) {
			return invalid(providerID, "terminal_prompts[%d].answers[%d]: an option needs the prompt's cursor, down and up", prompt, j)
		}
		if _, dup := seen[a.ID]; dup {
			return invalid(providerID, "terminal_prompts[%d].answers[%d]: duplicate id %q", prompt, j, a.ID)
		}
		seen[a.ID] = struct{}{}
	}
	return nil
}

func answerIncomplete(a spec.TerminalPromptAnswerSpec) bool {
	return anyBlank(a.ID, a.Label, a.Keys)
}

func optionUnnavigable(p spec.TerminalPromptSpec) bool {
	return anyBlank(p.Cursor, p.Down, p.Up)
}
