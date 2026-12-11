package thread

import "context"

type TelemetrySurface interface {
	TelemetryOnSurface(
		ctx context.Context,
		threadID string,
	) bool
}
