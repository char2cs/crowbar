package port

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type TelemetryParser interface {
	ParseTelemetry(
		raw []byte,
		now time.Time,
		channel model.Channel,
	) (
		telemetry.Telemetry,
		error,
	)
}
