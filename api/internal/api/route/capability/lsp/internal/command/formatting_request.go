package command

import (
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type formattingRequest struct {
	Path    string                   `json:"path" binding:"required"`
	Options domlsp.FormattingOptions `json:"options"`
}
