package assistance

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Engine interface {
	Completion(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
	Hover(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
	SignatureHelp(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
	CodeAction(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		rng span.Range,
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
