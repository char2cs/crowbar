package capability

import "context"

type Providers interface {
	RequireEnabled(
		ctx context.Context,
		id string,
	) error
}
