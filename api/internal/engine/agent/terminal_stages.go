package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/paste"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
)

type terminalStages struct {
	bracketedPaste paste.StopBracketedPaste
	screens        typed.Screens
}

func newTerminalStages(
	ports Ports,
) terminalStages {
	return terminalStages{
		bracketedPaste: paste.NewStopBracketedPaste(ports.TerminalScreen),
		screens:        typed.NewScreens(ports.TerminalScreen),
	}
}
