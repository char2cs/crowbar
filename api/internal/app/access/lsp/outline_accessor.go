package lsp

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type outlineAccessor struct {
	engine  outlineEngine
	threads Threads
}

func (a outlineAccessor) SemanticTokens(
	ctx context.Context,
	threadID string,
	filePath string,
	previousResultID string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SemanticTokens(ctx, cwd, cwd, filePath, previousResultID)
}

func (a outlineAccessor) SemanticTokensRange(
	ctx context.Context,
	threadID string,
	filePath string,
	rng span.Range,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SemanticTokensRange(ctx, cwd, cwd, filePath, rng)
}

func (a outlineAccessor) DocumentSymbol(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.DocumentSymbol(ctx, cwd, cwd, filePath)
}
