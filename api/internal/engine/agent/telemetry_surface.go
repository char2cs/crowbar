package agent

import "context"

func (f *Feed) TelemetryOnSurface(
	ctx context.Context,
	threadID string,
) bool {
	return f.surface.TelemetryOnChatSurface(ctx, threadID)
}
