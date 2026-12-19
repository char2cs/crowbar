package lsp

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type positionRequest struct {
	Path     string        `json:"path" binding:"required"`
	Position span.Position `json:"position"`
}
