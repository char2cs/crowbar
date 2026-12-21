package injection

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type Origin interface {
	MatchInjectedPrompt(
		prompt string,
	) (
		generic mapping.AliasDescriptorInjectedPromptSpec,
		found bool,
	)
}
