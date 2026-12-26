package resume

import (
	"context"
)

type Provider interface {
	LastActive(
		ctx context.Context,
		threadID string,
	) (
		providerID string,
		err error,
	)
}
