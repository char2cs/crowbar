package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type ReviveRequest struct {
	RequestID string
	Text      string
	Selection *selection.Selection
}
