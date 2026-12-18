package lsp

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Lifecycle interface {
	Restart(
		ctx context.Context,
		cwd string,
		filePath string,
	) (domlsp.ServerStatus, error)
	Release(
		ctx context.Context,
		cwd string,
	)
	Shutdown(
		ctx context.Context,
	)
}

type Opener interface {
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
}

type Observer interface {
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
