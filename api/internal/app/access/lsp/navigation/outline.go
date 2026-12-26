package navigation

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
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
		rng span.Range,
	) (json.RawMessage, error)
	DocumentSymbol(
		ctx context.Context,
		threadID string,
		filePath string,
	) (json.RawMessage, error)
}

func (a accessor) SemanticTokens(
	ctx context.Context,
	threadID string,
	filePath string,
	previousResultID string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SemanticTokens(ctx, cwd, cwd, filePath, previousResultID)
}

func (a accessor) SemanticTokensRange(
	ctx context.Context,
	threadID string,
	filePath string,
	rng span.Range,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SemanticTokensRange(ctx, cwd, cwd, filePath, rng)
}

func (a accessor) DocumentSymbol(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.DocumentSymbol(ctx, cwd, cwd, filePath)
}
