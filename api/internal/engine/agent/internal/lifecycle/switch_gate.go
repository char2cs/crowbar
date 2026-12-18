package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchGate struct {
	settled *SwitchSettled
	stale   *StopStale
	store   port.Ledger
	pending *SwitchPending
}

func NewSwitchGate(
	settled *SwitchSettled,
	stale *StopStale,
	store port.Ledger,
	pending *SwitchPending,
) *SwitchGate {
	return &SwitchGate{settled: settled, stale: stale, store: store, pending: pending}
}

func (g *SwitchGate) Clear(
	ctx context.Context,
	hold *threadhold.Hold,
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
		return false, fault.ErrBusy
	}
	return g.pending.WaitOut(ctx, hold, threadID)
}
