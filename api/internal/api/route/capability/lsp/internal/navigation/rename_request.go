package navigation

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type renameRequest struct {
	Path     string        `json:"path" binding:"required"`
	Position span.Position `json:"position"`
	NewName  string        `json:"newName" binding:"required"`
}
