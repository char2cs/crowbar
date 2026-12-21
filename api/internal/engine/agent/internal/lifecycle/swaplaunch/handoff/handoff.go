package handoff

import (
	"context"
)

type Handoff interface {
	Of(
		ctx context.Context,
		threadID string,
		providerID string,
		sessionID string,
	) (
		handover Conversation,
		err error,
	)
}
