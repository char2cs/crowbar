package telemetryfix

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

func Report() telemetry.Telemetry {
	return telemetry.Telemetry{
		ObservedAt: time.Unix(2_000, 0).UTC(),
		Source:     telemetry.SourceCallback,
		Model:      &telemetry.Identity{ID: "opus"},
	}
}
