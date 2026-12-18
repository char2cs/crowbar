package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type TelemetryUpdate struct {
	ThreadID string
	Report   *telemetry.Telemetry
	Revision int64
}
