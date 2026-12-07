package manager

import (
	"context"
	"io"

	"github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Server interface {
	OnDiagnostics(
		fn func(lsp.DiagnosticsEvent),
	)
	OnExit(
		fn func(),
	)
	Initialize(
		ctx context.Context,
		rootDir string,
	) error
	io.Closer
}
