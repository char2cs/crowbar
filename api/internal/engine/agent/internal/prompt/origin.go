package prompt

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const trimmedSpace = " \t\r\n"

type Origin struct {
	descriptor *mapping.AliasDescriptor
}

func NewOrigin(
	d *mapping.AliasDescriptor,
) *Origin {
	return &Origin{descriptor: d}
}

func (o *Origin) MatchInjectedPrompt(
	prompt string,
) (
	mapping.AliasDescriptorInjectedPromptSpec,
	bool,
) {
	if o.descriptor == nil || len(o.descriptor.InjectedPrompts) == 0 || prompt == "" {
		return mapping.AliasDescriptorInjectedPromptSpec{}, false
	}
	body := strings.TrimLeft(prompt, trimmedSpace)
	if body == "" {
		return mapping.AliasDescriptorInjectedPromptSpec{}, false
	}
	inner := unwrap(body)
	var generic mapping.AliasDescriptorInjectedPromptSpec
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
	candidate mapping.AliasDescriptorInjectedPromptSpec,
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
