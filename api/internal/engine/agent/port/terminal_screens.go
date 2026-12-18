package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type TerminalScreens interface {
	MatchTerminalPrompt(
		screen string,
	) (
		terminal.Prompt,
		bool,
	)
	MatchTerminalNotice(
		screen string,
	) (
		terminal.Notice,
		bool,
	)
}
