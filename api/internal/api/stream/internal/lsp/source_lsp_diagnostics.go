package lsp

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Diagnostics interface {
	DiagnosticsSnapshot(
		cwd string,
	) []lsp.Diagnostic
}
