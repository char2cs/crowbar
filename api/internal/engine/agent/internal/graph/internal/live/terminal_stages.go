package live

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/paste"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type TerminalStages struct {
	BracketedPaste paste.Bracketed
	Screens        typed.Screens
}

func NewTerminalStages(
	screen terminalport.ScreenReader,
) TerminalStages {
	return TerminalStages{
		BracketedPaste: paste.NewBracketed(screen),
		Screens:        typed.NewScreens(screen),
	}
}
