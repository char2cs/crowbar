package capability

import (
	"context"
)

type Telemetry interface {
	TelemetryOnChatSurface(
		ctx context.Context,
		threadID string,
	) bool
}
