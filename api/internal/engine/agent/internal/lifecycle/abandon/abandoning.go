package abandon

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type abandoning struct {
	conns      registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	injections supplier.Injections
	surfaces   presence.Surfaces
	dirs       runnerdep.Dirs
}

func NewSpawnAbandon(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	injections supplier.Injections,
	surfaces presence.Surfaces,
	dirs runnerdep.Dirs,
) SpawnAbandon {
	return &abandoning{conns: conns, injections: injections, surfaces: surfaces, dirs: dirs}
}

func (a *abandoning) Abandon(
	ctx context.Context,
	runnerID string,
	site environment.Paths,
) {
	a.conns.Drop(runnerID)
	a.injections.Forget(runnerID)
	a.surfaces.Drop(runnerID)
	a.dirs.Reap(ctx, site.Home, site.TmpDir)
}
