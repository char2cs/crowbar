package newthread

import "context"

type ReprovisionRoster interface {
	Of(
		ctx context.Context,
		space string,
		folder string,
	) (
		Contributors,
		error,
	)
}
