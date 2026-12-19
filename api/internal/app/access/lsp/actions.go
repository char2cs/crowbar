package lsp

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Actions interface {
	CodeAction(
		ctx context.Context,
		threadID string,
		filePath string,
		rng span.Range,
		diagnostics json.RawMessage,
	) (json.RawMessage, error)
	CodeLens(
		ctx context.Context,
		threadID string,
		filePath string,
	) (json.RawMessage, error)
	CodeLensResolve(
		ctx context.Context,
		threadID string,
		filePath string,
		lens json.RawMessage,
	) (json.RawMessage, error)
}
