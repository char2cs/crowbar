package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type commanderAccessor struct {
	engine  workbench.Commander
	threads Threads
}

func (a commanderAccessor) ExecuteCommand(
	ctx context.Context,
	threadID string,
	filePath string,
	command string,
	arguments json.RawMessage,
) (
	result domlsp.CommandResult,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return domlsp.CommandResult{}, err
	}
	return a.engine.ExecuteCommand(ctx, cwd, cwd, filePath, command, arguments)
}

func (a commanderAccessor) Formatting(
	ctx context.Context,
	threadID string,
	filePath string,
	options domlsp.FormattingOptions,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Formatting(ctx, cwd, cwd, filePath, options)
}
