package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Actions interface {
	CodeAction(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		rng span.Range,
		diagnostics json.RawMessage,
	) (json.RawMessage, error)
	CodeLens(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
	) (json.RawMessage, error)
	CodeLensResolve(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		lens json.RawMessage,
	) (json.RawMessage, error)
}

type Assistant interface {
	Completion(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
	Hover(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
	SignatureHelp(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
}

type Commander interface {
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
}
