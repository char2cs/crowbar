package inboundcore

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type PromptOrigin interface {
	MatchInjectedPrompt(
		prompt string,
	) (
		descriptor.InjectedPromptSpec,
		bool,
	)
}
