package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type assistantAccessor struct {
	engine  workbench.Assistant
	threads Threads
}

func (a assistantAccessor) Completion(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Completion(ctx, cwd, cwd, filePath, pos)
}

func (a assistantAccessor) Hover(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Hover(ctx, cwd, cwd, filePath, pos)
}

func (a assistantAccessor) SignatureHelp(
	ctx context.Context,
	threadID string,
	filePath string,
	pos domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SignatureHelp(ctx, cwd, cwd, filePath, pos)
}
