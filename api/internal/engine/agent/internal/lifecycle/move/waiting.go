package move

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type waiting struct {
	sweep ledger.Sweep
	store ledger.Ledger
}

func NewWaiter(
	sweep ledger.Sweep,
	store ledger.Ledger,
) Waiter {
	return &waiting{sweep: sweep, store: store}
}

func (w *waiting) Threads(
	ctx context.Context,
) (
	ids []string,
	err error,
) {
	threads, err := w.sweep.OpenChats(ctx)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: moves waiting: %w", err)
	}
	for _, id := range threads {
		st, err := w.store.State(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("lifecycle: moves waiting: %s: %w", id, err)
		}
		if _, ready := st.MoveReady(); ready {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
