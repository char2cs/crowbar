package contract

import "context"

type Providers interface {
	RequireEnabled(
		ctx context.Context,
		id string,
	) error
}
