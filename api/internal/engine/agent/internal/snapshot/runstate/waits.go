package runstate

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Waits interface {
	TerminalWait(
		threadID string,
	) domain.AgentTerminalWait
}
