package port

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type TelemetryParser interface {
	ParseTelemetry(
		raw []byte,
		now time.Time,
		channel session.Channel,
	) (
		telemetry.Telemetry,
		error,
	)
}
