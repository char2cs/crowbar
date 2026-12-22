package lsp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type navigatorEngine interface {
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
