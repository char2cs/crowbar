package lsp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Diagnostics interface {
	DiagnosticsSnapshot(
		cwd string,
	) []lsp.Diagnostic
	Release(
		ctx context.Context,
		cwd string,
	)
}
