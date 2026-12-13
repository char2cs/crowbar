package lsp

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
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
	pos domlsp.Position,
) (
	locs []domlsp.Location,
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
	pos domlsp.Position,
) (
	locs []domlsp.Location,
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
	pos domlsp.Position,
	newName string,
) (
	edit domlsp.WorkspaceEdit,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return domlsp.WorkspaceEdit{}, err
	}
	return a.engine.Rename(ctx, cwd, cwd, filePath, pos, newName)
}
