package telemetry

import (
	"context"

	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type Persistence interface {
	Save(
		ctx context.Context,
		row modeltelemetry.ChatTelemetry,
	) error
	Delete(
		ctx context.Context,
		threadID string,
	) error
	FindAll(
		ctx context.Context,
	) (
		[]modeltelemetry.ChatTelemetry,
		error,
	)
}
