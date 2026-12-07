package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Actions interface {
	CodeAction(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		rng domlsp.Range,
		diagnostics json.RawMessage,
	) (json.RawMessage, error)
	CodeLens(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
	) (json.RawMessage, error)
	CodeLensResolve(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		lens json.RawMessage,
	) (json.RawMessage, error)
}
