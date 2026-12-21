package idempotency

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Store struct {
	Ledger interface {
		Replay(
			ctx context.Context,
			key WriteKey,
			args []byte,
		) (
			result []byte,
			found bool,
			err error,
		)

		Remember(
			ctx context.Context,
			key WriteKey,
			args []byte,
			result []byte,
		) error
	}
	Calls interface {
		Call(
			ctx context.Context,
			key idempotency.Key,
			run Run,
		) (
			[]byte,
			error,
		)
	}
}

func New(
	records store.Keyed[Record, string],
	clock Clock,
) Store {
	held := newJournal(records, clock)
	return Store{Ledger: held, Calls: held}
}
