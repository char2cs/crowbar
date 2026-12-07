package port

import "context"

type LedgerSweep interface {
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
}
