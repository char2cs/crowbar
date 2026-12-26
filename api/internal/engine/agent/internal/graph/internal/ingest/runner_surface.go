package ingest

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
)

type runnerSurface struct {
	surfaces presence.Surfaces
}

func NewRunnerSurface(
	surfaces presence.Surfaces,
) runner.Surface {
	return runnerSurface{surfaces: surfaces}
}

func (r runnerSurface) ShowingNativeView(
	runnerID string,
) bool {
	return r.surfaces.Get(runnerID) == model.SurfaceTerminal
}
