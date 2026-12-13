package thread

import "context"

type CreateProviders interface {
	RequireEnabled(
		ctx context.Context,
		id string,
	) error
}
