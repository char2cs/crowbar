package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type termwaitState struct {
	screen    termwaitScreenCache
	published domain.AgentTerminalWait
}
