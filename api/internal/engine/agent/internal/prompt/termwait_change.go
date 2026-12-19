package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type termwaitChange struct {
	threadID string
	wait     domain.AgentTerminalWait
}
