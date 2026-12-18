package thread

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type LiveAttachedView[A any] struct {
	TerminalSessionID string
	Agent             A
	Template          template.Ctx
}
