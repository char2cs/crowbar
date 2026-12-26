package ledger

import "context"

type Sweep interface {
	OpenChats(
		ctx context.Context,
	) (
		[]string,
		error,
	)
	CompactingChats(
		ctx context.Context,
	) (
		[]string,
		error,
	)
	Forget(
		ctx context.Context,
		chatID string,
	) error
	Release(
		chatID string,
	)
}
