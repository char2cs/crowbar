package lsp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type navigatorAccessor struct {
	engine  workbench.Navigator
	threads Threads
}

func (a navigatorAccessor) Definition(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Definition(ctx, cwd, cwd, filePath, pos)
}

func (a navigatorAccessor) References(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
) (
	locs []span.Location,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.References(ctx, cwd, cwd, filePath, pos)
}

func (a navigatorAccessor) Rename(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
	newName string,
) (
	applied edit.WorkspaceEdit,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return edit.WorkspaceEdit{}, err
	}
	return a.engine.Rename(ctx, cwd, cwd, filePath, pos, newName)
}
