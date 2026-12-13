package newthread

import "context"

type ProvisionRoster interface {
	Of(
		ctx context.Context,
		space string,
		folder string,
	) (
		Contributors,
		error,
	)
}
