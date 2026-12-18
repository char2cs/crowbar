package capability

import (
	"context"
)

type CapabilitiesProvider interface {
	LastActive(
		ctx context.Context,
		threadID string,
	) (
		providerID string,
		err error,
	)
}
