package port

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type PromptOrigin interface {
	MatchInjectedPrompt(
		prompt string,
	) (
		model.InjectedPrompt,
		bool,
	)
}
