package runstate

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type Waits interface {
	TerminalWait(
		threadID string,
	) terminal.Wait
}
