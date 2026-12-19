package stream

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type SourceLspDiagnostics interface {
	DiagnosticsSnapshot(
		cwd string,
	) []lsp.Diagnostic
}
