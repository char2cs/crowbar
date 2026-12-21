package supplier

import (
	"context"
)

type Providers interface {
	RequireEnabled(
		ctx context.Context,
		providerID string,
	) error
	MCPEnabled(
		ctx context.Context,
		providerID string,
	) (
		bool,
		error,
	)
}
