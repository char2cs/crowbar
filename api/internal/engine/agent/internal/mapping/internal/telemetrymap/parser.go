package telemetrymap

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type Parser interface {
	ParseTelemetry(
		raw []byte,
		now time.Time,
		channel model.Channel,
	) (
		telemetry.Telemetry,
		error,
	)
	ParseProbe(
		raw []byte,
		now time.Time,
	) (
		telemetry.Telemetry,
		error,
	)
}
