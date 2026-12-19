package thread

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type LiveAttachedView[A any] struct {
	TerminalSessionID string
	Agent             A
	Template          model.TemplateCtx
}
