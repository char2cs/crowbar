package host

import (
	"context"
)

func (e *Host[S]) Release(
	ctx context.Context,
	cwd string,
) {
	e.mgr.ReleaseWorkspace(ctx, cwd)
}

func (e *Host[S]) Shutdown(
	ctx context.Context,
) {
	e.mgr.Shutdown(ctx)
}
