package exit

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type forgetting struct {
	injections    supplier.Injections
	surfaces      presence.Surfaces
	releaseRunner func(runnerID string)
}

func NewForget(
	injections supplier.Injections,
	surfaces presence.Surfaces,
	releaseRunner func(runnerID string),
) Forget {
	return &forgetting{injections: injections, surfaces: surfaces, releaseRunner: releaseRunner}
}

func (f *forgetting) Forget(
	runnerID string,
) {
	f.injections.Forget(runnerID)
	f.surfaces.Drop(runnerID)
	f.releaseRunner(runnerID)
}
