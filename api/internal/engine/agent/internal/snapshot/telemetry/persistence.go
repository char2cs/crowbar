package telemetry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Persistence interface {
	Save(
		ctx context.Context,
		row domain.AgentChatTelemetry,
	) error
	Delete(
		ctx context.Context,
		threadID string,
	) error
	FindAll(
		ctx context.Context,
	) (
		[]domain.AgentChatTelemetry,
		error,
	)
}
