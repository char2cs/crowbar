package handoff

import (
	"context"
)

type SwitchHandoff interface {
	Of(
		ctx context.Context,
		threadID string,
		providerID string,
		sessionID string,
	) (
		handover SwitchHandover,
		err error,
	)
}
