package navigation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Navigator interface {
	Definition(
		ctx context.Context,
		threadID string,
		filePath string,
		pos span.Position,
	) ([]span.Location, error)
	References(
		ctx context.Context,
		threadID string,
		filePath string,
		pos span.Position,
	) ([]span.Location, error)
	Rename(
		ctx context.Context,
		threadID string,
		filePath string,
		pos span.Position,
		newName string,
	) (edit.WorkspaceEdit, error)
}

func (a accessor) Definition(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Definition(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) References(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.References(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) Rename(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
	newName string,
) (
	applied edit.WorkspaceEdit,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return edit.WorkspaceEdit{}, err
	}
	return a.engine.Rename(ctx, cwd, cwd, filePath, pos, newName)
}
