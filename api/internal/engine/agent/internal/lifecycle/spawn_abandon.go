package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
)

type SpawnAbandon struct {
	conns      *RunnerConns
	injections SpawnInjections
	surfaces   *surface.Surfaces
	dirs       RunnerDirs
}

func NewSpawnAbandon(
	conns *RunnerConns,
	injections SpawnInjections,
	surfaces *surface.Surfaces,
	dirs RunnerDirs,
) *SpawnAbandon {
	return &SpawnAbandon{conns: conns, injections: injections, surfaces: surfaces, dirs: dirs}
}

func (a *SpawnAbandon) Abandon(
	ctx context.Context,
	runnerID string,
	site SpawnPaths,
) {
	a.conns.Drop(runnerID)
	a.injections.Forget(runnerID)
	a.surfaces.Drop(runnerID)
	a.dirs.Reap(ctx, site.Home, site.TmpDir)
}
