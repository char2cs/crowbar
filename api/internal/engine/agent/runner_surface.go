package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type runnerSurface struct {
	surfaces *thread.LiveSurfaces
}

func (r runnerSurface) ShowingNativeView(
	runnerID string,
) bool {
	return r.surfaces.Get(runnerID) == thread.SurfaceTerminal
}
