package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type ChatTelemetry interface {
	Store[telemetry.ChatTelemetry, string]
	StoreLister[telemetry.ChatTelemetry, string]
}
