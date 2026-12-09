package snapshot

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"

type TelemetryPublisher interface {
	Publish(
		threadID string,
		report thread.AliasModelTelemetry,
		revision int64,
	)
	Retract(
		threadID string,
		revision int64,
	)
}
