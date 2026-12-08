package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type TelemetryStore interface {
	Set(
		ctx context.Context,
		chatID string,
		report model.Telemetry,
	)
	Get(
		chatID string,
	) (
		model.Telemetry,
		bool,
	)
	Forget(
		ctx context.Context,
		chatID string,
	)
}
