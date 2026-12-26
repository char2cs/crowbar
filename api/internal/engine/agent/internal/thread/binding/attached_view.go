package binding

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type AttachedView[A any] struct {
	TerminalSessionID string
	Agent             A
	Template          template.Values
}
