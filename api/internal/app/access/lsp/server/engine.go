package server

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Engine interface {
	ExecuteCommand(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		command string,
		arguments json.RawMessage,
	) (domlsp.CommandResult, error)
	Formatting(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		options domlsp.FormattingOptions,
	) (json.RawMessage, error)
	Restart(
		ctx context.Context,
		cwd string,
		filePath string,
	) (domlsp.ServerStatus, error)
}
