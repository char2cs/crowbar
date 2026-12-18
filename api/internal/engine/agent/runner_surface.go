package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
)

type runnerSurface struct {
	surfaces  *surface.Surfaces
	telemetry *lifecycle.CapabilitiesTelemetry
}

func (r runnerSurface) ShowingNativeView(
	runnerID string,
) bool {
	return r.surfaces.Get(runnerID) == record.SurfaceTerminal
}

func (r runnerSurface) TelemetryOnChatSurface(
	ctx context.Context,
	threadID string,
) bool {
	return r.telemetry.TelemetryOnChatSurface(ctx, threadID)
}
