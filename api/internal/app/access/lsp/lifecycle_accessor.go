package lsp

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

type lifecycleAccessor struct {
	engine  workbench.Lifecycle
	threads Threads
}

func (a lifecycleAccessor) Restart(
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
	return a.engine.Restart(ctx, cwd, filePath)
}
