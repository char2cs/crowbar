package termcommand

import "context"

type Commands interface {
	Settle(
		ctx context.Context,
		threadID string,
	)
}
