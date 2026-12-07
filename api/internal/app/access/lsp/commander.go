package lsp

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
