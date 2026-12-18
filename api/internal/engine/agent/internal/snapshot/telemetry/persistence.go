package telemetry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Persistence interface {
	Save(
		ctx context.Context,
		row transcript.AliasAgentChatTelemetry,
	) error
	Delete(
		ctx context.Context,
		threadID string,
	) error
	FindAll(
		ctx context.Context,
	) (
		[]transcript.AliasAgentChatTelemetry,
		error,
	)
}
