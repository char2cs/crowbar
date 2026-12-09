package prompt

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const trimmedSpace = " \t\r\n"

type Origin struct {
	descriptor *descriptor.Descriptor
}

func NewOrigin(
	d *descriptor.Descriptor,
) *Origin {
	return &Origin{descriptor: d}
}

func (o *Origin) MatchInjectedPrompt(
	prompt string,
) (
	descriptor.InjectedPromptSpec,
	bool,
) {
	if o.descriptor == nil || len(o.descriptor.InjectedPrompts) == 0 || prompt == "" {
		return descriptor.InjectedPromptSpec{}, false
	}
	body := strings.TrimLeft(prompt, trimmedSpace)
	if body == "" {
		return descriptor.InjectedPromptSpec{}, false
	}
	inner := unwrap(body)
	var generic descriptor.InjectedPromptSpec
	var found bool
	for _, candidate := range o.descriptor.InjectedPrompts {
		if !opens(candidate, body) && !opens(candidate, inner) {
			continue
		}
		if candidate.Kind != "" {
			return candidate, true
		}
		if !found {
			generic, found = candidate, true
		}
	}
	return generic, found
}

func opens(
	candidate descriptor.InjectedPromptSpec,
	text string,
) bool {
	if text == "" {
		return false
	}
	if candidate.Needle != "" {
		return strings.HasPrefix(text, candidate.Needle)
	}
	return candidate.Match.Matches(text)
}

func unwrap(
	body string,
) string {
	if !strings.HasPrefix(body, "<") {
		return ""
	}
	end := strings.IndexByte(body, '>')
	if end < 0 || strings.ContainsAny(body[:end], "\r\n") {
		return ""
	}
	return strings.TrimLeft(body[end+1:], trimmedSpace)
}
