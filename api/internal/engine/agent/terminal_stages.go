package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
)

type terminalStages struct {
	bracketedPaste halt.StopBracketedPaste
	screens        *typed.Screens
}

func newTerminalStages(
	ports Ports,
) terminalStages {
	return terminalStages{
		bracketedPaste: halt.NewStopBracketedPaste(ports.TerminalScreen),
		screens:        typed.NewScreens(ports.TerminalScreen),
	}
}
