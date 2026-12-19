package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type termwaitScreenCache struct {
	session string
	gen     uint64
	text    string
	matched domain.AgentTerminalWait
	notice  model.TerminalNotice
}
