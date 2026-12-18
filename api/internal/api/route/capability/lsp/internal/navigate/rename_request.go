package navigate

import domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"

type renameRequest struct {
	Path     string          `json:"path" binding:"required"`
	Position domlsp.Position `json:"position"`
	NewName  string          `json:"newName" binding:"required"`
}
