package lsp

import (
	"context"
)

func (e *host[S]) Release(
	ctx context.Context,
	cwd string,
) {
	e.mgr.ReleaseWorkspace(ctx, cwd)
}

func (e *host[S]) Shutdown(
	ctx context.Context,
) {
	e.mgr.Shutdown(ctx)
}
