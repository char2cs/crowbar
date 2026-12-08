package contract

import "context"

type KeyedLedger interface {
	Replay(
		ctx context.Context,
		key KeyedKey,
		args []byte,
	) (
		result []byte,
		found bool,
		err error,
	)
	Remember(
		ctx context.Context,
		key KeyedKey,
		args []byte,
		result []byte,
	) error
}
