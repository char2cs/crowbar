package lsp

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type observerAccessor struct {
	engine  workbench.Observer
	threads Threads
}

func (a observerAccessor) DidClose(
	ctx context.Context,
	threadID string,
	filePath string,
) error {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return err
	}
	return a.engine.DidClose(ctx, cwd, cwd, filePath)
}

func (a observerAccessor) Diagnostics(
	ctx context.Context,
	threadID string,
) (
	diags []domlsp.Diagnostic,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.DiagnosticsSnapshot(cwd), nil
}

func (a observerAccessor) Status(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	status domlsp.ServerStatus,
	err error,
) {
	cwd, err := cwdOf(ctx, a.threads, threadID)
	if err != nil {
		return domlsp.ServerStatus{}, err
	}
	return a.engine.Status(cwd, filePath), nil
}
