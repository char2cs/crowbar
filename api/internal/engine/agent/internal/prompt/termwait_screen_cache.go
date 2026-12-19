package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type termwaitScreenCache struct {
	session string
	gen     uint64
	text    string
	matched terminal.Wait
	notice  model.TerminalNotice
}
