package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type termwaitEnding struct {
	runner session.Runner
	notice terminal.Notice
}
