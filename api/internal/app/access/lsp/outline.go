package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Outline interface {
	SemanticTokens(
		ctx context.Context,
		threadID string,
		filePath string,
		previousResultID string,
	) (json.RawMessage, error)
	SemanticTokensRange(
		ctx context.Context,
		threadID string,
		filePath string,
		rng domlsp.Range,
	) (json.RawMessage, error)
	DocumentSymbol(
		ctx context.Context,
		threadID string,
		filePath string,
	) (json.RawMessage, error)
}
