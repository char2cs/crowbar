package lsp

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type observerEngine interface {
	DidClose(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
	) error
	DiagnosticsSnapshot(
		cwd string,
	) []domlsp.Diagnostic
	Status(
		cwd string,
		filePath string,
	) domlsp.ServerStatus
}
