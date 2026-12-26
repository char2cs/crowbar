package provider

import (
	"context"
)

type Provider interface {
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
