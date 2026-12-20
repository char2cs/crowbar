package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type runnerSurface struct {
	surfaces *presence.Surfaces
}

func (r runnerSurface) ShowingNativeView(
	runnerID string,
) bool {
	return r.surfaces.Get(runnerID) == model.SurfaceTerminal
}
