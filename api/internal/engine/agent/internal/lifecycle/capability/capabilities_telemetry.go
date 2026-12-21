package capability

import (
	"context"
)

type CapabilitiesTelemetry interface {
	TelemetryOnChatSurface(
		ctx context.Context,
		threadID string,
	) bool
}
