package runstate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Waits interface {
	TerminalWait(
		threadID string,
	) terminal.Wait
}
