package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type TerminalScreens interface {
	MatchTerminalPrompt(
		screen string,
	) (
		model.TerminalPrompt,
		bool,
	)
	MatchTerminalNotice(
		screen string,
	) (
		model.TerminalNotice,
		bool,
	)
}
