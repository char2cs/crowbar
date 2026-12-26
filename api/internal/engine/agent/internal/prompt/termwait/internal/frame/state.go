package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type State struct {
	Screen    Cache
	Published terminal.Wait
}
