package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type terminalStages struct {
	bracketedPaste *lifecycle.StopBracketedPaste
	screens        *prompt.TerminalScreens
}

func newTerminalStages(
	ports Ports,
) terminalStages {
	return terminalStages{
		bracketedPaste: lifecycle.NewStopBracketedPaste(ports.TerminalScreen),
		screens:        prompt.NewTerminalScreens(ports.TerminalScreen),
	}
}
