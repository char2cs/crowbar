package substrate

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type promptTraits struct {
	descriptor *descriptor.Descriptor
	origin     injection.Origin
}

func (p promptTraits) PromptIsCommand(
	text string,
) bool {
	submit := p.descriptor.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return false
	}
	return slices.ContainsFunc(submit.Type.SkipPrefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}

func (p promptTraits) PromptLeadingSigils() (
	chars []string,
	escape string,
) {
	submit := p.descriptor.Presentation.PromptSubmit
	if submit == nil || submit.LeadingSigils == nil {
		return nil, ""
	}
	return slices.Clone(submit.LeadingSigils.Chars), submit.LeadingSigils.Escape
}

func (p promptTraits) MatchInjectedPrompt(
	text string,
) bool {
	_, found := p.origin.MatchInjectedPrompt(text)
	return found
}
