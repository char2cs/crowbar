package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type KeyedWrites struct {
	ledger   KeyedLedger
	call     domain.IdempotencyKey
	ordinals map[string]int
}

func (c *Contract) KeyedWrites(
	call domain.IdempotencyKey,
) *KeyedWrites {
	return &KeyedWrites{ledger: c.ledger, call: call, ordinals: map[string]int{}}
}

func (w *KeyedWrites) Create(
	ctx context.Context,
	importName string,
	args []byte,
	run KeyedRun,
) (
	result []byte,
	err error,
) {
	if w.call == "" {
		return run(ctx)
	}
	key := KeyedKey{Call: w.call, Import: importName, Ordinal: w.ordinals[importName]}
	w.ordinals[importName]++
	result, found, err := w.ledger.Replay(ctx, key, args)
	if err != nil || found {
		return result, err
	}
	result, err = run(ctx)
	if err != nil {
		return nil, err
	}
	if err = w.ledger.Remember(ctx, key, args, result); err != nil {
		return nil, err
	}
	return result, nil
}
