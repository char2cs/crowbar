package keyed

import "context"

type Ledger interface {
	Replay(
		ctx context.Context,
		key Key,
		args []byte,
	) (
		result []byte,
		found bool,
		err error,
	)
	Remember(
		ctx context.Context,
		key Key,
		args []byte,
		result []byte,
	) error
}
