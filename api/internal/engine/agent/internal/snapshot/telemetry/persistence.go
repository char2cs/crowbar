package telemetry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Persistence interface {
	Save(
		ctx context.Context,
		row agent.ChatTelemetry,
	) error
	Delete(
		ctx context.Context,
		threadID string,
	) error
	FindAll(
		ctx context.Context,
	) (
		[]agent.ChatTelemetry,
		error,
	)
}
