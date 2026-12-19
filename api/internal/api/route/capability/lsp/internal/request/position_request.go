package request

import domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"

type Position struct {
	Path     string          `json:"path" binding:"required"`
	Position domlsp.Position `json:"position"`
}
