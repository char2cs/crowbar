package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type ReviveCarrier[D any] interface {
	Plan(
		ctx context.Context,
		record thread.Record,
		providerID string,
	) (
		D,
		error,
	)
	Launch(
		ctx context.Context,
		hold *thread.LiveHold,
		record thread.Record,
		delivery D,
		request ReviveRequest,
	) (
		model.AgentPromptSubmission,
		error,
	)
}
