package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Navigator interface {
	Definition(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos domlsp.Position,
	) ([]domlsp.Location, error)
	References(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos domlsp.Position,
	) ([]domlsp.Location, error)
	Rename(
		ctx context.Context,
		cwd string,
		worktreePath string,
		filePath string,
		pos domlsp.Position,
		newName string,
	) (domlsp.WorkspaceEdit, error)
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
