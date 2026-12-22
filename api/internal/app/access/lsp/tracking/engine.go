package tracking

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Engine interface {
	DidOpen(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		languageID string,
		text string,
	) error
	DidChange(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		text string,
	) error
	DidSave(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
	) error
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
