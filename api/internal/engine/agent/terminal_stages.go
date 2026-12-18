package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type terminalStages struct {
	bracketedPaste *halt.StopBracketedPaste
	screens        *prompt.TerminalScreens
}

func newTerminalStages(
	ports Ports,
) terminalStages {
	return terminalStages{
		bracketedPaste: halt.NewStopBracketedPaste(ports.TerminalScreen),
		screens:        prompt.NewTerminalScreens(ports.TerminalScreen),
	}
}
