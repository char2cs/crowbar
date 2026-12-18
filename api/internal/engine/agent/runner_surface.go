package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type runnerSurface struct {
	surfaces  *thread.LiveSurfaces
	telemetry *capability.CapabilitiesTelemetry
}

func (r runnerSurface) ShowingNativeView(
	runnerID string,
) bool {
	return r.surfaces.Get(runnerID) == thread.SurfaceTerminal
}

func (r runnerSurface) TelemetryOnChatSurface(
	ctx context.Context,
	threadID string,
) bool {
	return r.telemetry.TelemetryOnChatSurface(ctx, threadID)
}
