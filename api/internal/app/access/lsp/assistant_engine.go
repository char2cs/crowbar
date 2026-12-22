package lsp

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type assistantEngine interface {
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
}
