package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type TelemetryPublisher interface {
	Publish(
		threadID string,
		report telemetry.Telemetry,
		revision int64,
	)
	Retract(
		threadID string,
		revision int64,
	)
}
