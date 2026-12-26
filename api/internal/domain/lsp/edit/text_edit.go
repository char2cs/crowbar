package edit

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type TextEdit struct {
	Range   span.Range `json:"range"`
	NewText string     `json:"newText"`
}
