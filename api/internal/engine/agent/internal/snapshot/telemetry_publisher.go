package snapshot

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type TelemetryPublisher interface {
	Publish(
		threadID string,
		report model.Telemetry,
		revision int64,
	)
	Retract(
		threadID string,
		revision int64,
	)
}
