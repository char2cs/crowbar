package termscreen

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func MatchTerminalPrompt(
	d *descriptor.Descriptor,
	screen string,
) (
	prompt provider.TerminalPrompt,
	matched bool,
) {
	if !TerminalPromptDeclared(d) || screen == "" {
		return provider.TerminalPrompt{}, false
	}
	haystack := squeeze(screen)
	if haystack == "" {
		return provider.TerminalPrompt{}, false
	}
	for index, declared := range d.TerminalPrompts {
		needle := squeeze(declared.Needle)
		if needle == "" || !strings.Contains(haystack, needle) {
			continue
		}
		answers := promptAnswers(d, index, screen)
		if declared.Kind != "" {
			return provider.TerminalPrompt{Kind: declared.Kind, Needle: declared.Needle, Answers: answers}, true
		}
		if !matched {
			prompt = provider.TerminalPrompt{Needle: declared.Needle, Answers: answers}
			matched = true
		}
	}
	return prompt, matched
}

func TerminalPromptDeclared(
	d *descriptor.Descriptor,
) bool {
	return d != nil && len(d.TerminalPrompts) > 0
}

func promptAnswers(
	d *descriptor.Descriptor,
	index int,
	screen string,
) (
	answers []provider.TerminalPromptAnswer,
) {
	declared := d.TerminalPrompts[index]
	for _, answer := range declared.Answers {
		aim := termpromptAim{
			cursor: declared.Cursor,
			down:   declared.Down,
			up:     declared.Up,
			option: answer.Option,
			keys:   answer.Keys,
		}
		keys, aimed := aim.keysFor(screen)
		if aimed {
			answers = append(answers, provider.TerminalPromptAnswer{ID: answer.ID, Label: answer.Label, Keys: keys})
		}
	}
	return answers
}
