package lsp

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type openerAccessor struct {
	engine  workbench.Opener
	threads Threads
}

func (a openerAccessor) DidOpen(
	ctx context.Context,
	threadID string,
	filePath string,
	languageID string,
	text string,
) error {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidOpen(ctx, cwd, cwd, filePath, languageID, text)
}

func (a openerAccessor) DidChange(
	ctx context.Context,
	threadID string,
	filePath string,
	text string,
) error {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidChange(ctx, cwd, cwd, filePath, text)
}

func (a openerAccessor) DidSave(
	ctx context.Context,
	threadID string,
	filePath string,
) error {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidSave(ctx, cwd, cwd, filePath)
}
