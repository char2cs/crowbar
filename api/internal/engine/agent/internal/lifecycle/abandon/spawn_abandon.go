package abandon

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SpawnAbandon struct {
	Conns      *live.RunnerConns
	injections spawnport.SpawnInjections
	surfaces   *thread.LiveSurfaces
	Dirs       runner.Dirs
}

func NewSpawnAbandon(
	conns *live.RunnerConns,
	injections spawnport.SpawnInjections,
	surfaces *thread.LiveSurfaces,
	dirs runner.Dirs,
) *SpawnAbandon {
	return &SpawnAbandon{Conns: conns, injections: injections, surfaces: surfaces, Dirs: dirs}
}

func (a *SpawnAbandon) Abandon(
	ctx context.Context,
	runnerID string,
	site render.SpawnPaths,
) {
	a.Conns.Drop(runnerID)
	a.injections.Forget(runnerID)
	a.surfaces.Drop(runnerID)
	a.Dirs.Reap(ctx, site.Home, site.TmpDir)
}
