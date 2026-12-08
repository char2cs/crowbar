package port

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type TelemetryParser interface {
	ParseTelemetry(
		raw []byte,
		now time.Time,
		channel model.Channel,
	) (
		model.Telemetry,
		error,
	)
}
