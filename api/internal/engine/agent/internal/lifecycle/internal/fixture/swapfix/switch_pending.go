package swapfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
)

type FakeLedgerWatcher struct {
	Store   *preparefix.FakeLedger
	OnWatch func()
	Err     error
}

func (w *FakeLedgerWatcher) Read(
	_ context.Context,
	_ string,
	_ int64,
	_ int,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

func (w *FakeLedgerWatcher) View(
	ctx context.Context,
	threadID string,
	fn func(ledger.State) error,
) error {
	st, err := w.Store.State(ctx, threadID)
	if err != nil {
		return err
	}
	return fn(st)
}

func (w *FakeLedgerWatcher) Watch(
	ctx context.Context,
	threadID string,
) (
	st ledger.State,
	changed <-chan struct{},
	err error,
) {
	if w.Err != nil {
		return ledger.State{}, nil, w.Err
	}
	if w.OnWatch != nil {
		w.OnWatch()
	}
	signal := make(chan struct{})
	close(signal)
	st, err = w.Store.State(ctx, threadID)
	return st, signal, err
}
