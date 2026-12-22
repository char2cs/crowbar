package keyed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
)

type writes struct {
	ledger   Ledger
	call     idempotency.Key
	ordinals map[string]int
}

func New(
	ledger Ledger,
	call idempotency.Key,
) Writer {
	return &writes{ledger: ledger, call: call, ordinals: map[string]int{}}
}

func (w *writes) Create(
	ctx context.Context,
	importName string,
	args []byte,
	run Run,
) (
	result []byte,
	err error,
) {
	if w.call == "" {
		return run(ctx)
	}
	key := Key{Call: w.call, Import: importName, Ordinal: w.ordinals[importName]}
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
