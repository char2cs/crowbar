package lsp

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Diagnostic struct {
	FilePath string     `json:"filePath"`
	Range    span.Range `json:"range"`
	Severity string     `json:"severity"`
	Message  string     `json:"message"`
	Source   string     `json:"source,omitempty"`
	Code     string     `json:"code,omitempty"`
}
