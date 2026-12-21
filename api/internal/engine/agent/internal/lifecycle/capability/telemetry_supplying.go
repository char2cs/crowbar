package capability

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type telemetrySupplying struct {
	capabilities Lookup
	channels     func(d *spawn.AliasDescriptor, surface string) bool
}

func NewTelemetry(
	capabilities Lookup,
	channels func(d *spawn.AliasDescriptor, surface string) bool,
) Telemetry {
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
	return t.channels(view.Descriptor, view.Record.Surface)
}
