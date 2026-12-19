package lsp

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Navigator interface {
	Definition(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) ([]span.Location, error)
	References(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
	) ([]span.Location, error)
	Rename(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos span.Position,
		newName string,
	) (edit.WorkspaceEdit, error)
}

type Outline interface {
	SemanticTokens(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		previousResultID string,
	) (json.RawMessage, error)
	SemanticTokensRange(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		rng domlsp.Range,
	) (json.RawMessage, error)
	DocumentSymbol(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
	) (json.RawMessage, error)
}
