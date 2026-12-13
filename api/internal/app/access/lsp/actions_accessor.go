package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type actionsAccessor struct {
	engine  workbench.Actions
	threads Threads
}

func (a actionsAccessor) CodeAction(
	ctx context.Context,
	threadID string,
	filePath string,
	rng domlsp.Range,
	diagnostics json.RawMessage,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeAction(ctx, cwd, cwd, filePath, rng, diagnostics)
}

func (a actionsAccessor) CodeLens(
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
	return a.engine.CodeLens(ctx, cwd, cwd, filePath)
}

func (a actionsAccessor) CodeLensResolve(
	ctx context.Context,
	threadID string,
	filePath string,
	lens json.RawMessage,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeLensResolve(ctx, cwd, cwd, filePath, lens)
}
