package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type outlineAccessor struct {
	engine  workbench.Outline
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
	rng domlsp.Range,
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
