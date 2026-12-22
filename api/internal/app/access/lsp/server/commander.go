package server

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Commander interface {
	ExecuteCommand(
		ctx context.Context,
		threadID string,
		filePath string,
		command string,
		arguments json.RawMessage,
	) (domlsp.CommandResult, error)
	Formatting(
		ctx context.Context,
		threadID string,
		filePath string,
		options domlsp.FormattingOptions,
	) (json.RawMessage, error)
}

func (a accessor) ExecuteCommand(
	ctx context.Context,
	threadID string,
	filePath string,
	command string,
	arguments json.RawMessage,
) (
	result domlsp.CommandResult,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return domlsp.CommandResult{}, err
	}
	return a.engine.ExecuteCommand(ctx, cwd, cwd, filePath, command, arguments)
}

func (a accessor) Formatting(
	ctx context.Context,
	threadID string,
	filePath string,
	options domlsp.FormattingOptions,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Formatting(ctx, cwd, cwd, filePath, options)
}
