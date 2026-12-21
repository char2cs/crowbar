package capability

import (
	"context"
	"log/slog"
)

type telemetrySupplying struct {
	capabilities CapabilitiesContext
	channels     CapabilitiesChannels
}

func NewCapabilitiesTelemetry(
	capabilities CapabilitiesContext,
	channels CapabilitiesChannels,
) CapabilitiesTelemetry {
	return &telemetrySupplying{capabilities: capabilities, channels: channels}
}

func (t *telemetrySupplying) TelemetryOnChatSurface(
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
