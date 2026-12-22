package terminal

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
)

type Screens interface {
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
