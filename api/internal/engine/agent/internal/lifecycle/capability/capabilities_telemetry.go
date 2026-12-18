package capability

import (
	"context"
	"log/slog"
)

type CapabilitiesTelemetry interface {
	TelemetryOnChatSurface(
		ctx context.Context,
		threadID string,
	) bool
}

type capabilitiesTelemetry struct {
	capabilities CapabilitiesContext
	channels     CapabilitiesChannels
}

func NewCapabilitiesTelemetry(
	capabilities CapabilitiesContext,
	channels CapabilitiesChannels,
) CapabilitiesTelemetry {
	return &capabilitiesTelemetry{capabilities: capabilities, channels: channels}
}

func (t *capabilitiesTelemetry) TelemetryOnChatSurface(
	ctx context.Context,
	threadID string,
) bool {
	view, err := t.capabilities.Of(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: resolve the thread's telemetry surface (keeping the gauge)",
			"thread_id", threadID, "err", err)
		return true
	}
	return t.channels.TelemetryOnSurface(view.Descriptor, view.Record.Surface)
}
