package provider

import (
	"context"
)

type SwitchProvider interface {
	Switch(
		ctx context.Context,
		threadID string,
		providerID string,
		surface string,
	) (
		runnerID string,
		err error,
	)
}
