package telemetryfix

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func Report() thread.AliasModelTelemetry {
	return thread.AliasModelTelemetry{
		ObservedAt: time.Unix(2_000, 0).UTC(),
		Source:     model.TelemetrySourceCallback,
		Model:      &model.Identity{ID: "opus"},
	}
}
