package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
)

type TerminalScreens interface {
	MatchTerminalPrompt(
		screen string,
	) (
		provider.TerminalPrompt,
		bool,
	)
	MatchTerminalNotice(
		screen string,
	) (
		provider.TerminalNotice,
		bool,
	)
}
