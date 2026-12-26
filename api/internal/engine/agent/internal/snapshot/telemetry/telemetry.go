package telemetry

import (
	"context"

	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type Telemetry interface {
	Set(
		ctx context.Context,
		threadID string,
		report modeltelemetry.Telemetry,
	)
	Get(
		threadID string,
	) (
		modeltelemetry.Telemetry,
		bool,
	)
	Forget(
		ctx context.Context,
		threadID string,
	)
}
