package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/screen"
)

type terminalStages struct {
	bracketedPaste *lifecycle.StopBracketedPaste
	screens        *screen.Reader
}

func newTerminalStages(
	ports Ports,
) terminalStages {
	return terminalStages{
		bracketedPaste: lifecycle.NewStopBracketedPaste(ports.TerminalScreen),
		screens:        screen.NewReader(ports.TerminalScreen),
	}
}
