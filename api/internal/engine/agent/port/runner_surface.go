package port

import "context"

type RunnerSurface interface {
	ShowingNativeView(
		runnerID string,
	) bool
	TelemetryOnChatSurface(
		ctx context.Context,
		chatID string,
	) bool
}
