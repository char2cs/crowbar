package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchGate interface {
	Clear(
		ctx context.Context,
		hold *lease.Hold,
		threadID string,
	) (
		retry bool,
		err error,
	)
}

type switchGate struct {
	settled SwitchSettled
	stale   halt.StopStale
	store   port.Ledger
	pending SwitchPending
}

func NewSwitchGate(
	settled SwitchSettled,
	stale halt.StopStale,
	store port.Ledger,
	pending SwitchPending,
) SwitchGate {
	return &switchGate{settled: settled, stale: stale, store: store, pending: pending}
}

func (g *switchGate) Clear(
	ctx context.Context,
	hold *lease.Hold,
	threadID string,
) (
	retry bool,
	err error,
) {
	if err = g.settled.Wait(ctx, hold, threadID); err != nil {
		return false, err
	}
	if err = g.stale.Settle(ctx, threadID); err != nil {
		return false, err
	}
	st, err := g.store.State(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	if st.Busy() {
		return false, record.ErrBusy
	}
	return g.pending.WaitOut(ctx, hold, threadID)
}
