package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type ReviveRequest struct {
	RequestID string
	Text      string
	Selection *model.Selection
}
