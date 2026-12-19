package origin

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const trimmedSpace = " \t\r\n"

type Matcher struct {
	descriptor *mapping.AliasDescriptor
}

func NewMatcher(
	d *mapping.AliasDescriptor,
) *Matcher {
	return &Matcher{descriptor: d}
}

func (o *Matcher) MatchInjectedPrompt(
	prompt string,
) (
	generic mapping.AliasDescriptorInjectedPromptSpec,
	found bool,
) {
	noCandidates := o.descriptor == nil || len(o.descriptor.InjectedPrompts) == 0
	if noCandidates || prompt == "" {
		return generic, false
	}
	body := strings.TrimLeft(prompt, trimmedSpace)
	if body == "" {
		return generic, false
	}
	inner := unwrap(body)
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
