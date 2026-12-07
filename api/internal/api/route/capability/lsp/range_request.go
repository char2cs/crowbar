package lsp

import (
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type rangeRequest struct {
	Path        string          `json:"path" binding:"required"`
	Range       domlsp.Range    `json:"range"`
	Diagnostics json.RawMessage `json:"diagnostics,omitempty"`
}
