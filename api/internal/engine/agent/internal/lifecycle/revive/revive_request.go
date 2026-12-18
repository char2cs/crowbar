package revive

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Request struct {
	RequestID string
	Text      string
	Selection *model.Selection
}
