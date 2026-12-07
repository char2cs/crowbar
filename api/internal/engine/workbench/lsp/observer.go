package lsp

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Observer interface {
	DidClose(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
	) error
	Diagnostics(
		cwd string,
	) []domlsp.Diagnostic
	Status(
		cwd string,
		filePath string,
	) domlsp.ServerStatus
}
