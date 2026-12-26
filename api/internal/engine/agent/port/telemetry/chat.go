package telemetry

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

type Chat interface {
	record.Store[telemetry.ChatTelemetry, string]
	record.Lister[telemetry.ChatTelemetry, string]
}
