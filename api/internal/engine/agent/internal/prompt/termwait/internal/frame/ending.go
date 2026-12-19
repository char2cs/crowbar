package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Ending struct {
	Runner session.Runner
	Notice terminal.Notice
}
