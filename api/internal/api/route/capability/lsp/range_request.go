package lsp

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type rangeRequest struct {
	Path        string          `json:"path" binding:"required"`
	Range       span.Range      `json:"range"`
	Diagnostics json.RawMessage `json:"diagnostics,omitempty"`
}
